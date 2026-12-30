package main

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const maxDownload int64 = 256 << 30

func allowedURL(u *url.URL) bool {
	return u != nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && (u.Port() == "" || u.Port() == "443")
}
func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !netip.MustParsePrefix("100.64.0.0/10").Contains(ip) && !netip.MustParsePrefix("64:ff9b::/96").Contains(ip)
}
func dialPublic(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, e := net.SplitHostPort(addr)
	if e != nil {
		return nil, e
	}
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if e != nil {
		return nil, e
	}
	for _, ip := range ips {
		if !public(ip) {
			continue
		}
		d := net.Dialer{Timeout: 12 * time.Second}
		if conn, e := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port)); e == nil {
			return conn, nil
		}
	}
	return nil, errors.New("Host unreachable")
}

var client = &http.Client{
	Transport: &http.Transport{DialContext: dialPublic, DisableCompression: true, TLSHandshakeTimeout: 15 * time.Second, ResponseHeaderTimeout: 30 * time.Second},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 6 || !allowedURL(r.URL) {
			return errors.New("Unsupported redirect")
		}
		return nil
	},
}

type progress struct {
	State             string
	Downloaded, Total int64
}
type notify func(progress)

func transfer(ctx context.Context, c *http.Client, j *job, link string, report notify) error {
	req, e := http.NewRequestWithContext(ctx, "GET", link, nil)
	if e != nil || !allowedURL(req.URL) {
		return errors.New("A direct HTTPS file is required")
	}
	part := filepath.Join(j.Folder, "download.part")
	f, e := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	offset, e := f.Seek(0, io.SeekEnd)
	if e != nil {
		return e
	}
	if offset > 0 && j.Tag != "" && offset < j.Total {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
		req.Header.Set("If-Range", j.Tag)
	}
	res, e := c.Do(req)
	if e != nil {
		return errors.New("Download interrupted or host unavailable. Retry or choose another source.")
	}
	defer res.Body.Close()
	if strings.HasPrefix(strings.ToLower(res.Header.Get("Content-Type")), "text/") {
		return errors.New("This host returned a web page. Choose a direct file or use the original launcher.")
	}
	if res.ContentLength > maxDownload {
		return errors.New("File exceeds 256 GiB")
	}
	switch res.StatusCode {
	case 206:
		if req.Header.Get("Range") == "" || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", offset, j.Total-1, j.Total) || res.ContentLength != j.Total-offset || res.Header.Get("ETag") != j.Tag {
			return errors.New("Source changed. Cancel and restart.")
		}
	case 200:
		if e = f.Truncate(0); e != nil {
			return e
		}
		if _, e = f.Seek(0, 0); e != nil {
			return e
		}
		offset = 0
		j.Total = max(0, res.ContentLength)
		j.Tag = res.Header.Get("ETag")
		if !strings.HasPrefix(j.Tag, "\"") {
			j.Tag = ""
		}
		if e = j.save(); e != nil {
			return e
		}
	default:
		return errors.New("Download unavailable (HTTP " + strconv.Itoa(res.StatusCode) + "). Choose another source.")
	}
	if e = spaceFor(j.Folder, j.Total-offset); e != nil {
		return e
	}
	buf := make([]byte, 256<<10)
	last := time.Time{}
	idle := time.AfterFunc(90*time.Second, func() { res.Body.Close() })
	defer idle.Stop()
	for {
		n, err := res.Body.Read(buf)
		idle.Reset(90 * time.Second)
		if n > 0 {
			offset += int64(n)
			if offset > maxDownload {
				return errors.New("Download too large")
			}
			if _, e = f.Write(buf[:n]); e != nil {
				return e
			}
			if time.Since(last) > 300*time.Millisecond {
				report(progress{"downloading", offset, j.Total})
				last = time.Now()
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New("Transfer interrupted. Resume to retry.")
		}
	}
	if j.Total > 0 && offset != j.Total {
		return errors.New("Incomplete transfer")
	}
	j.Total = offset
	return f.Close()
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.r.Read(p)
}
func unpack(ctx context.Context, path, folder string, report notify) error {
	z, e := zip.OpenReader(path)
	if e != nil {
		return errors.New("Expected a ZIP game or Windows installer. This link may require the original launcher.")
	}
	defer z.Close()
	if len(z.File) == 0 || len(z.File) > 200000 {
		return errors.New("Unsupported ZIP size")
	}
	var total, done int64
	for _, item := range z.File {
		if item.UncompressedSize64 > uint64(maxDownload-total) || item.Flags&1 != 0 {
			return errors.New("Encrypted ZIP or expanded size exceeds 256 GiB")
		}
		total += int64(item.UncompressedSize64)
	}
	if e = spaceFor(folder, total); e != nil {
		return e
	}
	root, e := os.OpenRoot(folder)
	if e != nil {
		return e
	}
	defer root.Close()
	last := time.Time{}
	for _, item := range z.File {
		if e = ctx.Err(); e != nil {
			return e
		}
		name := strings.TrimSuffix(item.Name, "/")
		if strings.ContainsAny(name, "\\:") || !filepath.IsLocal(name) || name == "." || filepath.ToSlash(filepath.Clean(name)) != name || (!item.Mode().IsRegular() && !item.FileInfo().IsDir()) {
			return errors.New("Unsafe ZIP entry")
		}
		parts := strings.Split(name, "/")
		dir := ""
		for i, p := range parts {
			if i == len(parts)-1 && !item.FileInfo().IsDir() {
				break
			}
			dir = filepath.Join(dir, p)
			if e = root.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
				return e
			}
		}
		if item.FileInfo().IsDir() {
			continue
		}
		in, e := item.Open()
		if e != nil {
			return e
		}
		out, e := root.OpenFile(filepath.FromSlash(name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			in.Close()
			return e
		}
		n, err := io.Copy(out, io.LimitReader(cancelReader{ctx, in}, int64(item.UncompressedSize64)+1))
		closeErr := out.Close()
		in.Close()
		if err != nil || closeErr != nil || n != int64(item.UncompressedSize64) {
			return errors.New("ZIP extraction failed. Check available space and archive integrity.")
		}
		if e = markDownload(filepath.Join(folder, filepath.FromSlash(name))); e != nil {
			return e
		}
		done += n
		if time.Since(last) > 300*time.Millisecond {
			report(progress{"installing", done, total})
			last = time.Now()
		}
	}
	return nil
}

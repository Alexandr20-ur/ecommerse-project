package vkClient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DownloadURL скачивает файл по публичному URL (фото ВК и т.п.).
func (c *Client) DownloadURL(ctx context.Context, fileURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("DownloadURL: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("DownloadURL: status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// UploadMessageDoc загружает документ для отправки в диалог и возвращает attachment "doc{owner}_{id}".
// Собственный таймаут: callback VK часто даёт короткий ctx, а CDN-загрузка дольше.
func (c *Client) UploadMessageDoc(ctx context.Context, peerID int, filename string, data []byte) (string, error) {
	upCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 60*time.Second)
	defer cancel()

	uploadURL, err := c.docsGetMessagesUploadServer(upCtx, peerID)
	if err != nil {
		return "", err
	}

	fileToken, err := c.uploadMultipartFile(upCtx, normalizeUploadURL(uploadURL), filename, data)
	if err != nil {
		return "", err
	}

	ownerID, docID, err := c.docsSave(upCtx, fileToken, filename)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("doc%d_%d", ownerID, docID), nil
}

func normalizeUploadURL(raw string) string {
	u := strings.ReplaceAll(raw, `\/`, "/")
	u = strings.ReplaceAll(u, `\`, "")
	return u
}

func (c *Client) docsGetMessagesUploadServer(ctx context.Context, peerID int) (string, error) {
	params := url.Values{}
	params.Set("type", "doc")
	params.Set("peer_id", strconv.Itoa(peerID))
	if c.groupID > 0 {
		params.Set("group_id", strconv.Itoa(c.groupID))
	}
	params.Set("v", c.apiVersion)

	body, err := c.do(ctx, "docs.getMessagesUploadServer", params.Encode())
	if err != nil {
		return "", err
	}

	var resp struct {
		Response struct {
			UploadURL string `json:"upload_url"`
		} `json:"response"`
		Error *struct {
			Code int    `json:"error_code"`
			Msg  string `json:"error_msg"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", err
	}
	if resp.Error != nil {
		return "", fmt.Errorf("docs.getMessagesUploadServer: %d %s", resp.Error.Code, resp.Error.Msg)
	}
	if resp.Response.UploadURL == "" {
		return "", fmt.Errorf("docs.getMessagesUploadServer: empty upload_url")
	}
	return resp.Response.UploadURL, nil
}

func (c *Client) uploadMultipartFile(ctx context.Context, uploadURL, filename string, data []byte) (string, error) {
	baseName := filepath.Base(filename)
	if baseName == "" || baseName == "." {
		baseName = "document.pdf"
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", baseName)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}

	payload := buf.Bytes()
	contentType := w.FormDataContentType()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)
	// Часть CDN VK ломается на Expect: 100-continue → 405.
	req.Header.Del("Expect")
	if u, err := url.Parse(uploadURL); err == nil && u.Scheme != "" && u.Host != "" {
		origin := u.Scheme + "://" + u.Host
		req.Header.Set("Origin", origin)
		req.Header.Set("Referer", origin+"/")
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; AutoMasterBot/1.0)")
	req.ContentLength = int64(len(payload))
	// Чтобы при 302/301 тело можно было повторить POST (иначе клиент уходит в GET → 405).
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(payload)), nil
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ForceAttemptHTTP2:     false,
			ExpectContinueTimeout: 0,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			// Сохраняем POST+multipart на редиректах CDN.
			orig := via[0]
			req.Method = http.MethodPost
			req.Header = orig.Header.Clone()
			req.Header.Del("Authorization")
			req.Header.Set("Content-Type", contentType)
			req.ContentLength = orig.ContentLength
			if orig.GetBody != nil {
				body, err := orig.GetBody()
				if err != nil {
					return err
				}
				req.Body = body
				req.GetBody = orig.GetBody
			}
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload file: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return "", fmt.Errorf("upload file: status %d body=%s", resp.StatusCode, snippet)
	}

	var uploaded struct {
		File  string `json:"file"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &uploaded); err != nil {
		return "", fmt.Errorf("upload parse: %w body=%s", err, string(body))
	}
	if uploaded.Error != "" {
		return "", fmt.Errorf("upload error: %s", uploaded.Error)
	}
	if uploaded.File == "" {
		return "", fmt.Errorf("upload: empty file token")
	}
	return uploaded.File, nil
}

func (c *Client) docsSave(ctx context.Context, fileToken, title string) (ownerID, docID int, err error) {
	params := url.Values{}
	params.Set("file", fileToken)
	params.Set("title", title)
	params.Set("v", c.apiVersion)

	body, err := c.do(ctx, "docs.save", params.Encode())
	if err != nil {
		return 0, 0, err
	}

	var resp struct {
		Response struct {
			Type string `json:"type"`
			Doc  struct {
				ID      int `json:"id"`
				OwnerID int `json:"owner_id"`
			} `json:"doc"`
		} `json:"response"`
		Error *struct {
			Code int    `json:"error_code"`
			Msg  string `json:"error_msg"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, 0, fmt.Errorf("docs.save parse: %w", err)
	}
	if resp.Error != nil {
		return 0, 0, fmt.Errorf("docs.save: %d %s", resp.Error.Code, resp.Error.Msg)
	}
	return resp.Response.Doc.OwnerID, resp.Response.Doc.ID, nil
}

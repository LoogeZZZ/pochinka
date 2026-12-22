package health

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	youtube "github.com/kkdai/youtube/v2"
)

const (
	// videoID - публичный ролик: важно не содержимое, а то, что поток с
	// googlevideo реально грузится.
	videoID = "dQw4w9WgXcQ"
	// videoMinBytes - сколько байт видео читаем. ТСПУ замедляет поток после
	// первых килобайт, поэтому порог больше, чем у проверки страницы.
	videoMinBytes = 256 << 10
)

var videoClient = &http.Client{Timeout: 20 * time.Second}

// checkVideo проверяет не только сайт YouTube, но и загрузку самого видео:
// берёт страницу ролика, получает ссылку на поток (googlevideo) и читает
// первые videoMinBytes байт.
func checkVideo(ctx context.Context) Result {
	if ctx.Err() != nil {
		return Result{Detail: shortErr(ctx.Err())}
	}
	start := time.Now()
	var err error
	// Один раз пробуем ещё раз: сразу после запуска обхода первый запрос
	// может получить разовый сброс, хотя видео потом грузится.
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(700 * time.Millisecond):
			case <-ctx.Done():
				return Result{Detail: shortErr(ctx.Err()), Latency: time.Since(start).Milliseconds()}
			}
		}
		_, err = fetchVideoSegment(ctx)
		if err == nil {
			break
		}
	}
	ms := time.Since(start).Milliseconds()
	if err != nil {
		return Result{Detail: shortErr(err), Latency: ms}
	}
	return Result{OK: true, Latency: ms}
}

func fetchVideoSegment(ctx context.Context) (int64, error) {
	cl := youtube.Client{HTTPClient: videoClient}
	v, err := cl.GetVideoContext(ctx, "https://www.youtube.com/watch?v="+videoID)
	if err != nil {
		return 0, fmt.Errorf("страница видео: %w", err)
	}
	f := pickVideoFormat(v.Formats)
	if f == nil {
		return 0, errors.New("нет доступных форматов видео")
	}
	u, err := cl.GetStreamURLContext(ctx, v, f)
	if err != nil {
		return 0, fmt.Errorf("ссылка на поток: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", videoMinBytes-1))
	resp, err := videoClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return 0, fmt.Errorf("googlevideo: HTTP %d", resp.StatusCode)
	}
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, videoMinBytes))
	if err != nil {
		return n, err
	}
	if n < videoMinBytes {
		return n, fmt.Errorf("видео оборвалось: %d КБ из %d", n>>10, videoMinBytes>>10)
	}
	return n, nil
}

// pickVideoFormat - цельный mp4 (itag 18: видео и звук, 360p), как при
// обычном просмотре; если такого нет - первый видеопоток.
func pickVideoFormat(fs youtube.FormatList) *youtube.Format {
	for i := range fs {
		if fs[i].ItagNo == 18 {
			return &fs[i]
		}
	}
	for i := range fs {
		if strings.HasPrefix(fs[i].MimeType, "video/") {
			return &fs[i]
		}
	}
	if len(fs) > 0 {
		return &fs[0]
	}
	return nil
}

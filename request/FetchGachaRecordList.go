package request

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	maxHistoryResponseBytes = 1 << 20
	maxHistoryCursorBytes   = 4 << 10
)

var ErrHistoryCredentialsRejected = errors.New("history credentials rejected")

type GachaResponseBody struct {
	Code *int            `json:"code"`
	Data json.RawMessage `json:"data"`
}

type GachaRecord struct {
	PoolId         int64 `json:"pool_id"`
	ItemId         int64 `json:"item"`
	GachaTimestamp int64 `json:"time"`
}

type GachaRecordListData struct {
	RecordList []GachaRecord `json:"list"`
	Next       string        `json:"next"`
}

func FetchGachaRecordList(ctx context.Context, client *http.Client, gachaURL, accessToken, next string, poolType int64) (GachaRecordListData, error) {
	// The captured URL may use HTTP. Upgrade directly to retain the POST body.
	if resource, found := strings.CutPrefix(gachaURL, "http://"); found {
		gachaURL = "https://" + resource
	}
	target, err := url.Parse(gachaURL)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil {
		return GachaRecordListData{}, errors.New("invalid history URL")
	}

	values := url.Values{"type_id": {strconv.FormatInt(poolType, 10)}}
	if next != "" {
		values.Set("next", next)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), strings.NewReader(values.Encode()))
	if err != nil {
		return GachaRecordListData{}, errors.New("could not build history request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", accessToken)

	resp, err := client.Do(req)
	if err != nil {
		return GachaRecordListData{}, historyIOError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return GachaRecordListData{}, fmt.Errorf("%w (HTTP %d)", ErrHistoryCredentialsRejected, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return GachaRecordListData{}, fmt.Errorf("history request failed (HTTP %d)", resp.StatusCode)
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxHistoryResponseBytes+1))
	if err != nil {
		return GachaRecordListData{}, historyIOError(ctx, err)
	}
	if len(bodyBytes) > maxHistoryResponseBytes {
		return GachaRecordListData{}, errors.New("history response exceeded the size limit")
	}

	var body GachaResponseBody
	if err := json.Unmarshal(bodyBytes, &body); err != nil || body.Code == nil {
		return GachaRecordListData{}, errors.New("invalid history response")
	}
	if *body.Code != 0 {
		return GachaRecordListData{}, fmt.Errorf("history request rejected (code %d)", *body.Code)
	}
	var data *GachaRecordListData
	if err := json.Unmarshal(body.Data, &data); err != nil || data == nil {
		return GachaRecordListData{}, errors.New("invalid history page")
	}
	if len(data.Next) > maxHistoryCursorBytes {
		return GachaRecordListData{}, errors.New("history page cursor exceeded the size limit")
	}
	return *data, nil
}

func historyIOError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("history request timed out")
	}
	return errors.New("could not read history from the server")
}

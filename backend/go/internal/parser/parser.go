package parser

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io/ioutil"
	"strconv"

	"github.com/timosha256/exchange-info-collector/internal/models"
	"github.com/timosha256/exchange-info-collector/pkg/logger"
	"github.com/valyala/fasthttp"
)

type AnnouncementParser struct {
	logger *logger.Logger
}

const (
	BinanceAnnouncementURL = "https://www.binance.com/bapi/composite/v1/public/cms/article/list/query?type=1&catalogId=48"
	BybitAnnouncementURL   = "https://announcements.bybit.com/x-api/announcements/api/search/v1/index/announcement-posts_en"
	OKXAnnouncementURL     = "https://www.okx.com/v2/support/home/web"
)

func NewAnnouncementParser(logger *logger.Logger) *AnnouncementParser {
	return &AnnouncementParser{
		logger: logger,
	}
}

func (p *AnnouncementParser) ParseBinance(pageNo int, pageSize int) ([]models.Announcement, error) {
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(BinanceAnnouncementURL)

	q := req.URI().QueryArgs()
	q.Add("pageNo", strconv.Itoa(pageNo))
	q.Add("pageSize", strconv.Itoa(pageSize))

	if err := fasthttp.Do(req, resp); err != nil {
		p.logger.Error("Could not get Binance announcements:", err)
		return nil, err
	}

	if resp.StatusCode() == 200 {
		var r models.BinanceAnnouncementResponse

		body := resp.Body()
		body, err := p.decompressResponseBody(resp, body)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(body, &r); err != nil {
			p.logger.Error("Could not parse data:", err)
			return nil, err
		}

		if len(r.Data.Catalogs) > 0 {
			lst := r.Data.Catalogs[0].Articles
			for i := range lst {
				// lst[i].ID = uuid.New().String()
				lst[i].ID = lst[i].Title
			}

			return lst, nil
		}
	}

	return nil, nil
}

func (p *AnnouncementParser) ParserBybit(query string, page int, hitsPerPage int, filters string) ([]models.Announcement, error) {
	requestBody := map[string]interface{}{
		"query":       query,
		"page":        page,
		"hitsPerPage": hitsPerPage,
		"filters":     filters,
	}
	jsonRequestBody, err := json.Marshal(requestBody)
	p.logger.Info("JSON request body:", jsonRequestBody)
	if err != nil {
		p.logger.Error("Could not marshal Bybit post request data:", err)
		return nil, err
	}

	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(BybitAnnouncementURL)
	req.Header.SetMethod("POST")
	req.Header.SetContentType("application/json")
	req.SetBody(jsonRequestBody)

	if err := fasthttp.Do(req, resp); err != nil {
		p.logger.Error("Could not get Bybit data:", err)
		return nil, err
	}

	p.logger.Info("Status:", resp.StatusCode())
	p.logger.Info("Headers:", resp.Header.String())
	p.logger.Info("Body:", string(resp.Body()))

	if resp.StatusCode() == 200 {
		var r models.BybitAnnouncementResponse

		body := resp.Body()
		body, err = p.decompressResponseBody(resp, body)
		p.logger.Info("Response body", body)

		if err := json.Unmarshal(body, &r); err != nil {
			p.logger.Error("Could not parse data:", err)
			return nil, err
		}

		if len(r.Result.Hits) > 0 {
			lst := r.Result.Hits
			for i := range lst {
				lst[i].ID = lst[i].Title
			}

			return lst, nil
		}
	}

	return nil, nil
}

func (p *AnnouncementParser) decompressResponseBody(resp *fasthttp.Response, body []byte) ([]byte, error) {
	if bytes.Equal(resp.Header.ContentEncoding(), []byte("gzip")) {
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			p.logger.Error("Could not create gzip reader", err)
			return body, err
		}
		defer reader.Close()

		decompressed, err := ioutil.ReadAll(reader)
		if err != nil {
			p.logger.Error("Could not read gzip body:", err)
			return body, err
		}

		body = decompressed
	}

	return body, nil
}

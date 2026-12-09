package controller

import (
	"io"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/core/xrlog"
	"xr-game-server/errercode"
	"xr-game-server/module/call"
	"xr-game-server/module/upload"
)

// HandleSaveCallScreenshot Sofie 等新前缀复用同一套截屏 multipart 解析。
func HandleSaveCallScreenshot(r *ghttp.Request) {
	handleSaveCallScreenshot(r)
}

func handleSaveCallScreenshot(r *ghttp.Request) {
	orderId, fileName, fileContentType, fileSize, data, err := parseCallScreenshotMultipart(r)
	var imageURL string
	if err != nil {
		r.SetError(err)
	} else {
		res, saveErr := call.SaveCallScreenshot(r.Context(), orderId, fileName, data)
		err = saveErr
		if res != nil {
			imageURL = res.ImageUrl
		}
		if saveErr != nil {
			r.SetError(saveErr)
		} else {
			httpserver.SetHandlerResponseData(r, res)
		}
	}
	xrlog.DetailLog.Infof(r.Context(),
		"call/saveCallScreenshot raw multipart,reqId=%v,authId=%d,contentType=%q,contentLength=%d,orderId=%d,fileFilename=%q,fileContentType=%q,fileSize=%d,imageUrl=%q,err=%v",
		r.GetHeader(httpserver.ReqId, ""),
		httpserver.GetAuthId(r.Context()),
		r.Header.Get("Content-Type"),
		r.ContentLength,
		orderId,
		fileName,
		fileContentType,
		fileSize,
		imageURL,
		err,
	)
}

func parseCallScreenshotMultipart(r *ghttp.Request) (orderId uint64, fileName, fileContentType string, fileSize int, data []byte, err error) {
	if r == nil || r.Request == nil {
		return 0, "", "", 0, nil, errercode.CreateCode(errercode.InvalidParam)
	}
	reader, err := r.Request.MultipartReader()
	if err != nil {
		return 0, "", "", 0, nil, errercode.CreateCode(errercode.InvalidParam)
	}
	var orderText string
	seenFile := false
	maxSize := int64(upload.GetAppImageMaxSize())
	for {
		part, nextErr := reader.NextPart()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			return 0, fileName, fileContentType, fileSize, nil, errercode.CreateCode(errercode.InvalidParam)
		}
		formName := part.FormName()
		name := strings.TrimSpace(part.FileName())
		if name != "" {
			if formName != "file" || seenFile {
				part.Close()
				return 0, fileName, fileContentType, fileSize, nil, errercode.CreateCode(errercode.InvalidParam)
			}
			seenFile = true
			fileName = name
			fileContentType = part.Header.Get("Content-Type")
			data, err = readCallScreenshotFile(part, maxSize)
			part.Close()
			fileSize = len(data)
			if err != nil {
				return 0, fileName, fileContentType, fileSize, nil, err
			}
			continue
		}
		value, readErr := readCallScreenshotText(part)
		part.Close()
		if readErr != nil {
			return 0, fileName, fileContentType, fileSize, nil, readErr
		}
		if formName == "orderId" {
			orderText = strings.TrimSpace(value)
		}
	}
	if !seenFile || orderText == "" {
		return 0, fileName, fileContentType, fileSize, nil, errercode.CreateCode(errercode.InvalidParam)
	}
	orderId, parseErr := strconv.ParseUint(orderText, 10, 64)
	if parseErr != nil || orderId == 0 {
		return 0, fileName, fileContentType, fileSize, nil, errercode.CreateCode(errercode.InvalidParam)
	}
	return orderId, fileName, fileContentType, fileSize, data, nil
}

func readCallScreenshotFile(part *multipart.Part, maxSize int64) ([]byte, error) {
	if maxSize < 0 {
		maxSize = 0
	}
	body, err := io.ReadAll(io.LimitReader(part, maxSize+1))
	if err != nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if int64(len(body)) > maxSize {
		return nil, errercode.CreateCode(errercode.AppImageFileTooLarge)
	}
	if len(body) == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	return body, nil
}

func readCallScreenshotText(part *multipart.Part) (string, error) {
	const maxBytes = 64
	body, err := io.ReadAll(io.LimitReader(part, maxBytes+1))
	if err != nil {
		return "", errercode.CreateCode(errercode.InvalidParam)
	}
	if len(body) > maxBytes {
		return "", errercode.CreateCode(errercode.InvalidParam)
	}
	return string(body), nil
}

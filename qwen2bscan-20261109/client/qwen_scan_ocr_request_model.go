// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQwenScanOcrRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataBase64(v string) *QwenScanOcrRequest
	GetDataBase64() *string
	SetDataType(v string) *QwenScanOcrRequest
	GetDataType() *string
	SetDataUrl(v string) *QwenScanOcrRequest
	GetDataUrl() *string
	SetInputConfigs(v string) *QwenScanOcrRequest
	GetInputConfigs() *string
	SetServiceOption(v string) *QwenScanOcrRequest
	GetServiceOption() *string
}

type QwenScanOcrRequest struct {
	// example:
	//
	// iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Z4xkAAAAASUVORK5CYII=
	DataBase64 *string `json:"dataBase64,omitempty" xml:"dataBase64,omitempty"`
	// example:
	//
	// image
	DataType *string `json:"dataType,omitempty" xml:"dataType,omitempty"`
	// example:
	//
	// https://example.com/images/sample.png
	DataUrl *string `json:"dataUrl,omitempty" xml:"dataUrl,omitempty"`
	// example:
	//
	// {"function_option":"RecognizeGeneralDocument"}
	InputConfigs *string `json:"inputConfigs,omitempty" xml:"inputConfigs,omitempty"`
	// example:
	//
	// ocr
	ServiceOption *string `json:"serviceOption,omitempty" xml:"serviceOption,omitempty"`
}

func (s QwenScanOcrRequest) String() string {
	return dara.Prettify(s)
}

func (s QwenScanOcrRequest) GoString() string {
	return s.String()
}

func (s *QwenScanOcrRequest) GetDataBase64() *string {
	return s.DataBase64
}

func (s *QwenScanOcrRequest) GetDataType() *string {
	return s.DataType
}

func (s *QwenScanOcrRequest) GetDataUrl() *string {
	return s.DataUrl
}

func (s *QwenScanOcrRequest) GetInputConfigs() *string {
	return s.InputConfigs
}

func (s *QwenScanOcrRequest) GetServiceOption() *string {
	return s.ServiceOption
}

func (s *QwenScanOcrRequest) SetDataBase64(v string) *QwenScanOcrRequest {
	s.DataBase64 = &v
	return s
}

func (s *QwenScanOcrRequest) SetDataType(v string) *QwenScanOcrRequest {
	s.DataType = &v
	return s
}

func (s *QwenScanOcrRequest) SetDataUrl(v string) *QwenScanOcrRequest {
	s.DataUrl = &v
	return s
}

func (s *QwenScanOcrRequest) SetInputConfigs(v string) *QwenScanOcrRequest {
	s.InputConfigs = &v
	return s
}

func (s *QwenScanOcrRequest) SetServiceOption(v string) *QwenScanOcrRequest {
	s.ServiceOption = &v
	return s
}

func (s *QwenScanOcrRequest) Validate() error {
	return dara.Validate(s)
}

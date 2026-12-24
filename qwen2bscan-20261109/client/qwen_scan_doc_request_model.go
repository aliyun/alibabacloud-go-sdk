// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQwenScanDocRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataBase64(v string) *QwenScanDocRequest
	GetDataBase64() *string
	SetDataType(v string) *QwenScanDocRequest
	GetDataType() *string
	SetDataUrl(v string) *QwenScanDocRequest
	GetDataUrl() *string
	SetInputConfigs(v string) *QwenScanDocRequest
	GetInputConfigs() *string
	SetServiceOption(v string) *QwenScanDocRequest
	GetServiceOption() *string
}

type QwenScanDocRequest struct {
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
	// {"function_option":"enhance"}
	InputConfigs *string `json:"inputConfigs,omitempty" xml:"inputConfigs,omitempty"`
	// example:
	//
	// scan
	ServiceOption *string `json:"serviceOption,omitempty" xml:"serviceOption,omitempty"`
}

func (s QwenScanDocRequest) String() string {
	return dara.Prettify(s)
}

func (s QwenScanDocRequest) GoString() string {
	return s.String()
}

func (s *QwenScanDocRequest) GetDataBase64() *string {
	return s.DataBase64
}

func (s *QwenScanDocRequest) GetDataType() *string {
	return s.DataType
}

func (s *QwenScanDocRequest) GetDataUrl() *string {
	return s.DataUrl
}

func (s *QwenScanDocRequest) GetInputConfigs() *string {
	return s.InputConfigs
}

func (s *QwenScanDocRequest) GetServiceOption() *string {
	return s.ServiceOption
}

func (s *QwenScanDocRequest) SetDataBase64(v string) *QwenScanDocRequest {
	s.DataBase64 = &v
	return s
}

func (s *QwenScanDocRequest) SetDataType(v string) *QwenScanDocRequest {
	s.DataType = &v
	return s
}

func (s *QwenScanDocRequest) SetDataUrl(v string) *QwenScanDocRequest {
	s.DataUrl = &v
	return s
}

func (s *QwenScanDocRequest) SetInputConfigs(v string) *QwenScanDocRequest {
	s.InputConfigs = &v
	return s
}

func (s *QwenScanDocRequest) SetServiceOption(v string) *QwenScanDocRequest {
	s.ServiceOption = &v
	return s
}

func (s *QwenScanDocRequest) Validate() error {
	return dara.Validate(s)
}

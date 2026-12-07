// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadBindDevicesTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMainBizType(v string) *DownloadBindDevicesTemplateRequest
	GetMainBizType() *string
}

type DownloadBindDevicesTemplateRequest struct {
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
}

func (s DownloadBindDevicesTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s DownloadBindDevicesTemplateRequest) GoString() string {
	return s.String()
}

func (s *DownloadBindDevicesTemplateRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *DownloadBindDevicesTemplateRequest) SetMainBizType(v string) *DownloadBindDevicesTemplateRequest {
	s.MainBizType = &v
	return s
}

func (s *DownloadBindDevicesTemplateRequest) Validate() error {
	return dara.Validate(s)
}

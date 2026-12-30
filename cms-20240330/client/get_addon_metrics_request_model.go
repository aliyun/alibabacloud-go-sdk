// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAddonMetricsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunLang(v string) *GetAddonMetricsRequest
	GetAliyunLang() *string
	SetEnvironmentType(v string) *GetAddonMetricsRequest
	GetEnvironmentType() *string
	SetVersion(v string) *GetAddonMetricsRequest
	GetVersion() *string
}

type GetAddonMetricsRequest struct {
	// The locale. Default value: zh. Valid values: zh, en.
	//
	// example:
	//
	// zh
	AliyunLang *string `json:"aliyunLang,omitempty" xml:"aliyunLang,omitempty"`
	// The environment.
	//
	// example:
	//
	// CS
	EnvironmentType *string `json:"environmentType,omitempty" xml:"environmentType,omitempty"`
	// The component version.
	//
	// example:
	//
	// 0.1.1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetAddonMetricsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsRequest) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsRequest) GetAliyunLang() *string {
	return s.AliyunLang
}

func (s *GetAddonMetricsRequest) GetEnvironmentType() *string {
	return s.EnvironmentType
}

func (s *GetAddonMetricsRequest) GetVersion() *string {
	return s.Version
}

func (s *GetAddonMetricsRequest) SetAliyunLang(v string) *GetAddonMetricsRequest {
	s.AliyunLang = &v
	return s
}

func (s *GetAddonMetricsRequest) SetEnvironmentType(v string) *GetAddonMetricsRequest {
	s.EnvironmentType = &v
	return s
}

func (s *GetAddonMetricsRequest) SetVersion(v string) *GetAddonMetricsRequest {
	s.Version = &v
	return s
}

func (s *GetAddonMetricsRequest) Validate() error {
	return dara.Validate(s)
}

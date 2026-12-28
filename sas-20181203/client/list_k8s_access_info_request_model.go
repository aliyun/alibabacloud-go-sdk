// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListK8sAccessInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunYundunGatewayApiName(v string) *ListK8sAccessInfoRequest
	GetAliyunYundunGatewayApiName() *string
	SetAliyunYundunGatewayPopName(v string) *ListK8sAccessInfoRequest
	GetAliyunYundunGatewayPopName() *string
	SetAliyunYundunGatewayProjectName(v string) *ListK8sAccessInfoRequest
	GetAliyunYundunGatewayProjectName() *string
	SetClusterId(v string) *ListK8sAccessInfoRequest
	GetClusterId() *string
	SetLang(v string) *ListK8sAccessInfoRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListK8sAccessInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type ListK8sAccessInfoRequest struct {
	// Deprecated
	//
	// **[Deprecated]*	- This parameter is deprecated and can be ignored.
	//
	// example:
	//
	// deprecated
	AliyunYundunGatewayApiName *string `json:"AliyunYundunGatewayApiName,omitempty" xml:"AliyunYundunGatewayApiName,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This parameter is deprecated and can be ignored.
	//
	// example:
	//
	// deprecated
	AliyunYundunGatewayPopName *string `json:"AliyunYundunGatewayPopName,omitempty" xml:"AliyunYundunGatewayPopName,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This parameter is deprecated and can be ignored.
	//
	// example:
	//
	// deprecated
	AliyunYundunGatewayProjectName *string `json:"AliyunYundunGatewayProjectName,omitempty" xml:"AliyunYundunGatewayProjectName,omitempty"`
	// Optional. If you specify this parameter, the system queries only the independent installation records for the current multi-cloud lifecycle under the trusted tenant.
	//
	// example:
	//
	// cf3824769c85441b4bf3****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListK8sAccessInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListK8sAccessInfoRequest) GoString() string {
	return s.String()
}

func (s *ListK8sAccessInfoRequest) GetAliyunYundunGatewayApiName() *string {
	return s.AliyunYundunGatewayApiName
}

func (s *ListK8sAccessInfoRequest) GetAliyunYundunGatewayPopName() *string {
	return s.AliyunYundunGatewayPopName
}

func (s *ListK8sAccessInfoRequest) GetAliyunYundunGatewayProjectName() *string {
	return s.AliyunYundunGatewayProjectName
}

func (s *ListK8sAccessInfoRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListK8sAccessInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *ListK8sAccessInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListK8sAccessInfoRequest) SetAliyunYundunGatewayApiName(v string) *ListK8sAccessInfoRequest {
	s.AliyunYundunGatewayApiName = &v
	return s
}

func (s *ListK8sAccessInfoRequest) SetAliyunYundunGatewayPopName(v string) *ListK8sAccessInfoRequest {
	s.AliyunYundunGatewayPopName = &v
	return s
}

func (s *ListK8sAccessInfoRequest) SetAliyunYundunGatewayProjectName(v string) *ListK8sAccessInfoRequest {
	s.AliyunYundunGatewayProjectName = &v
	return s
}

func (s *ListK8sAccessInfoRequest) SetClusterId(v string) *ListK8sAccessInfoRequest {
	s.ClusterId = &v
	return s
}

func (s *ListK8sAccessInfoRequest) SetLang(v string) *ListK8sAccessInfoRequest {
	s.Lang = &v
	return s
}

func (s *ListK8sAccessInfoRequest) SetResourceDirectoryAccountId(v int64) *ListK8sAccessInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListK8sAccessInfoRequest) Validate() error {
	return dara.Validate(s)
}

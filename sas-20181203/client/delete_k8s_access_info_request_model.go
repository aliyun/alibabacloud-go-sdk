// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteK8sAccessInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunYundunGatewayApiName(v string) *DeleteK8sAccessInfoRequest
	GetAliyunYundunGatewayApiName() *string
	SetAliyunYundunGatewayPopName(v string) *DeleteK8sAccessInfoRequest
	GetAliyunYundunGatewayPopName() *string
	SetAliyunYundunGatewayProjectName(v string) *DeleteK8sAccessInfoRequest
	GetAliyunYundunGatewayProjectName() *string
	SetClusterId(v string) *DeleteK8sAccessInfoRequest
	GetClusterId() *string
	SetId(v int64) *DeleteK8sAccessInfoRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteK8sAccessInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteK8sAccessInfoRequest struct {
	// Deprecated
	//
	// **[Deprecated]*	- This parameter is deprecated. You can ignore it.
	//
	// example:
	//
	// None
	AliyunYundunGatewayApiName *string `json:"AliyunYundunGatewayApiName,omitempty" xml:"AliyunYundunGatewayApiName,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This parameter is deprecated. You can ignore it.
	//
	// example:
	//
	// None
	AliyunYundunGatewayPopName *string `json:"AliyunYundunGatewayPopName,omitempty" xml:"AliyunYundunGatewayPopName,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This parameter is deprecated. You can ignore it.
	//
	// example:
	//
	// None
	AliyunYundunGatewayProjectName *string `json:"AliyunYundunGatewayProjectName,omitempty" xml:"AliyunYundunGatewayProjectName,omitempty"`
	// Both the directory cluster ID and the record ID are required to delete a multi-cloud installation. If omitted, the legacy self-managed path is retained.
	//
	// example:
	//
	// cf3824769c85441b4bf3****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The default value generated for Kubernetes access. You can obtain the ID by calling the [GenerateK8sAccessInfo](https://help.aliyun.com/document_detail/2623602.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteK8sAccessInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteK8sAccessInfoRequest) GoString() string {
	return s.String()
}

func (s *DeleteK8sAccessInfoRequest) GetAliyunYundunGatewayApiName() *string {
	return s.AliyunYundunGatewayApiName
}

func (s *DeleteK8sAccessInfoRequest) GetAliyunYundunGatewayPopName() *string {
	return s.AliyunYundunGatewayPopName
}

func (s *DeleteK8sAccessInfoRequest) GetAliyunYundunGatewayProjectName() *string {
	return s.AliyunYundunGatewayProjectName
}

func (s *DeleteK8sAccessInfoRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DeleteK8sAccessInfoRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteK8sAccessInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteK8sAccessInfoRequest) SetAliyunYundunGatewayApiName(v string) *DeleteK8sAccessInfoRequest {
	s.AliyunYundunGatewayApiName = &v
	return s
}

func (s *DeleteK8sAccessInfoRequest) SetAliyunYundunGatewayPopName(v string) *DeleteK8sAccessInfoRequest {
	s.AliyunYundunGatewayPopName = &v
	return s
}

func (s *DeleteK8sAccessInfoRequest) SetAliyunYundunGatewayProjectName(v string) *DeleteK8sAccessInfoRequest {
	s.AliyunYundunGatewayProjectName = &v
	return s
}

func (s *DeleteK8sAccessInfoRequest) SetClusterId(v string) *DeleteK8sAccessInfoRequest {
	s.ClusterId = &v
	return s
}

func (s *DeleteK8sAccessInfoRequest) SetId(v int64) *DeleteK8sAccessInfoRequest {
	s.Id = &v
	return s
}

func (s *DeleteK8sAccessInfoRequest) SetResourceDirectoryAccountId(v int64) *DeleteK8sAccessInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteK8sAccessInfoRequest) Validate() error {
	return dara.Validate(s)
}

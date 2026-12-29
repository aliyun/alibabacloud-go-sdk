// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetDetailByUuidRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetAssetDetailByUuidRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetAssetDetailByUuidRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *GetAssetDetailByUuidRequest
	GetSourceIp() *string
	SetUuid(v string) *GetAssetDetailByUuidRequest
	GetUuid() *string
}

type GetAssetDetailByUuidRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > Call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
	//
	// example:
	//
	// 120.245.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The UUID of the asset to query.
	//
	// > Call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9e6cad93-a379-46fd-a701-9bbf02f4****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s GetAssetDetailByUuidRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAssetDetailByUuidRequest) GoString() string {
	return s.String()
}

func (s *GetAssetDetailByUuidRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAssetDetailByUuidRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAssetDetailByUuidRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *GetAssetDetailByUuidRequest) GetUuid() *string {
	return s.Uuid
}

func (s *GetAssetDetailByUuidRequest) SetLang(v string) *GetAssetDetailByUuidRequest {
	s.Lang = &v
	return s
}

func (s *GetAssetDetailByUuidRequest) SetResourceDirectoryAccountId(v int64) *GetAssetDetailByUuidRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAssetDetailByUuidRequest) SetSourceIp(v string) *GetAssetDetailByUuidRequest {
	s.SourceIp = &v
	return s
}

func (s *GetAssetDetailByUuidRequest) SetUuid(v string) *GetAssetDetailByUuidRequest {
	s.Uuid = &v
	return s
}

func (s *GetAssetDetailByUuidRequest) Validate() error {
	return dara.Validate(s)
}

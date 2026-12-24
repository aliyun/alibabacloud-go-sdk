// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCloudAssetMatchOperatorsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *ListCloudAssetMatchOperatorsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListCloudAssetMatchOperatorsRequest
	GetResourceDirectoryAccountId() *int64
}

type ListCloudAssetMatchOperatorsRequest struct {
	// Specifies the language of requests and responses. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListCloudAssetMatchOperatorsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAssetMatchOperatorsRequest) GoString() string {
	return s.String()
}

func (s *ListCloudAssetMatchOperatorsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCloudAssetMatchOperatorsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCloudAssetMatchOperatorsRequest) SetLang(v string) *ListCloudAssetMatchOperatorsRequest {
	s.Lang = &v
	return s
}

func (s *ListCloudAssetMatchOperatorsRequest) SetResourceDirectoryAccountId(v int64) *ListCloudAssetMatchOperatorsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCloudAssetMatchOperatorsRequest) Validate() error {
	return dara.Validate(s)
}

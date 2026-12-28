// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageBaselineDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBaselineItemKey(v string) *DescribeImageBaselineDetailRequest
	GetBaselineItemKey() *string
	SetImageUuid(v string) *DescribeImageBaselineDetailRequest
	GetImageUuid() *string
	SetLang(v string) *DescribeImageBaselineDetailRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineDetailRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageBaselineDetailRequest struct {
	// The key of the baseline sub-item.
	//
	// > You can call the [DescribeImageBaselineItemList](~~DescribeImageBaselineItemList~~) operation to obtain this parameter from the BaselineItemInfos[].BaselineItemKey parameter in the response.
	//
	// This parameter is required. If this parameter is not specified, the API returns HTTP 400 and the error code -101.
	//
	// example:
	//
	// Values include but are not limited to: ak_leak, duplicate_uid, duplicate_pwd_hash, and non_pwd_user
	BaselineItemKey *string `json:"BaselineItemKey,omitempty" xml:"BaselineItemKey,omitempty"`
	// The UUID of the image.
	//
	// example:
	//
	// 06293273b67d19516cfcc712194f****
	ImageUuid *string `json:"ImageUuid,omitempty" xml:"ImageUuid,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageBaselineDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageBaselineDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageBaselineDetailRequest) GetBaselineItemKey() *string {
	return s.BaselineItemKey
}

func (s *DescribeImageBaselineDetailRequest) GetImageUuid() *string {
	return s.ImageUuid
}

func (s *DescribeImageBaselineDetailRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageBaselineDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageBaselineDetailRequest) SetBaselineItemKey(v string) *DescribeImageBaselineDetailRequest {
	s.BaselineItemKey = &v
	return s
}

func (s *DescribeImageBaselineDetailRequest) SetImageUuid(v string) *DescribeImageBaselineDetailRequest {
	s.ImageUuid = &v
	return s
}

func (s *DescribeImageBaselineDetailRequest) SetLang(v string) *DescribeImageBaselineDetailRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageBaselineDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageBaselineDetailRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageBuildRiskByKeyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeImageBuildRiskByKeyRequest
	GetCurrentPage() *int32
	SetImageUuid(v string) *DescribeImageBuildRiskByKeyRequest
	GetImageUuid() *string
	SetLang(v string) *DescribeImageBuildRiskByKeyRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeImageBuildRiskByKeyRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeImageBuildRiskByKeyRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskKey(v string) *DescribeImageBuildRiskByKeyRequest
	GetRiskKey() *string
	SetStatus(v int32) *DescribeImageBuildRiskByKeyRequest
	GetStatus() *int32
}

type DescribeImageBuildRiskByKeyRequest struct {
	// The page number of the current page in a paging query. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The UUID of the image.
	//
	// example:
	//
	// a910053dd4710173ecc9e9d8931f****
	ImageUuid *string `json:"ImageUuid,omitempty" xml:"ImageUuid,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return per page in a paging query. Default value: 20. If you do not specify this parameter, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The key of the build risk rule.
	//
	// > You can obtain this parameter by calling the [DescribeImageBuildRiskList](~~DescribeImageBuildRiskList~~) operation.
	//
	// example:
	//
	// no_user
	RiskKey *string `json:"RiskKey,omitempty" xml:"RiskKey,omitempty"`
	// The status of the alert events to query. Valid values:
	//
	// - **0**: Unhandled.
	//
	// - **1**: Ignored.
	//
	// - **2**: False positive.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeImageBuildRiskByKeyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageBuildRiskByKeyRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageBuildRiskByKeyRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageBuildRiskByKeyRequest) GetImageUuid() *string {
	return s.ImageUuid
}

func (s *DescribeImageBuildRiskByKeyRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageBuildRiskByKeyRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageBuildRiskByKeyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageBuildRiskByKeyRequest) GetRiskKey() *string {
	return s.RiskKey
}

func (s *DescribeImageBuildRiskByKeyRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeImageBuildRiskByKeyRequest) SetCurrentPage(v int32) *DescribeImageBuildRiskByKeyRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) SetImageUuid(v string) *DescribeImageBuildRiskByKeyRequest {
	s.ImageUuid = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) SetLang(v string) *DescribeImageBuildRiskByKeyRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) SetPageSize(v int32) *DescribeImageBuildRiskByKeyRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageBuildRiskByKeyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) SetRiskKey(v string) *DescribeImageBuildRiskByKeyRequest {
	s.RiskKey = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) SetStatus(v int32) *DescribeImageBuildRiskByKeyRequest {
	s.Status = &v
	return s
}

func (s *DescribeImageBuildRiskByKeyRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetDataDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsyncQuery(v bool) *SddpGetDataDashboardRequest
	GetAsyncQuery() *bool
	SetBucketName(v string) *SddpGetDataDashboardRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpGetDataDashboardRequest
	GetBucketRegionId() *string
	SetLang(v string) *SddpGetDataDashboardRequest
	GetLang() *string
}

type SddpGetDataDashboardRequest struct {
	// Specifies whether to query asynchronously. The default value is synchronous query. If you set this parameter to true and the SyncStatus is Processing, poll the API with the same parameters.
	AsyncQuery *bool `json:"AsyncQuery,omitempty" xml:"AsyncQuery,omitempty"`
	// A compatibility parameter. The region-level dashboard queries the entire region by default. Passing this value does not filter results by bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region to which the bucket belongs. Select this region when you call the operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpGetDataDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpGetDataDashboardRequest) GoString() string {
	return s.String()
}

func (s *SddpGetDataDashboardRequest) GetAsyncQuery() *bool {
	return s.AsyncQuery
}

func (s *SddpGetDataDashboardRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpGetDataDashboardRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpGetDataDashboardRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpGetDataDashboardRequest) SetAsyncQuery(v bool) *SddpGetDataDashboardRequest {
	s.AsyncQuery = &v
	return s
}

func (s *SddpGetDataDashboardRequest) SetBucketName(v string) *SddpGetDataDashboardRequest {
	s.BucketName = &v
	return s
}

func (s *SddpGetDataDashboardRequest) SetBucketRegionId(v string) *SddpGetDataDashboardRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpGetDataDashboardRequest) SetLang(v string) *SddpGetDataDashboardRequest {
	s.Lang = &v
	return s
}

func (s *SddpGetDataDashboardRequest) Validate() error {
	return dara.Validate(s)
}

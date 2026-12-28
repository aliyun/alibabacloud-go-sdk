// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetBucketStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsyncQuery(v bool) *SddpGetBucketStatisticsRequest
	GetAsyncQuery() *bool
	SetBucketName(v string) *SddpGetBucketStatisticsRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpGetBucketStatisticsRequest
	GetBucketRegionId() *string
	SetLang(v string) *SddpGetBucketStatisticsRequest
	GetLang() *string
}

type SddpGetBucketStatisticsRequest struct {
	// Specifies whether to query asynchronously. The default value is synchronous query. If you set this parameter to true and the SyncStatus is Processing, poll the operation with the same parameters.
	AsyncQuery *bool `json:"AsyncQuery,omitempty" xml:"AsyncQuery,omitempty"`
	// The name of the OSS bucket.
	//
	// This parameter is required.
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
	// The language of the localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpGetBucketStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsRequest) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsRequest) GetAsyncQuery() *bool {
	return s.AsyncQuery
}

func (s *SddpGetBucketStatisticsRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpGetBucketStatisticsRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpGetBucketStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpGetBucketStatisticsRequest) SetAsyncQuery(v bool) *SddpGetBucketStatisticsRequest {
	s.AsyncQuery = &v
	return s
}

func (s *SddpGetBucketStatisticsRequest) SetBucketName(v string) *SddpGetBucketStatisticsRequest {
	s.BucketName = &v
	return s
}

func (s *SddpGetBucketStatisticsRequest) SetBucketRegionId(v string) *SddpGetBucketStatisticsRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpGetBucketStatisticsRequest) SetLang(v string) *SddpGetBucketStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *SddpGetBucketStatisticsRequest) Validate() error {
	return dara.Validate(s)
}

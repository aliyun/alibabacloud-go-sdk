// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOssBucketScanStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketNameList(v []*string) *GetOssBucketScanStatisticRequest
	GetBucketNameList() []*string
	SetResourceDirectoryAccountId(v int64) *GetOssBucketScanStatisticRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *GetOssBucketScanStatisticRequest
	GetSource() *string
}

type GetOssBucketScanStatisticRequest struct {
	// The list of bucket names.
	BucketNameList []*string `json:"BucketNameList,omitempty" xml:"BucketNameList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The data source. Valid values:
	//
	// - **API**: API detection
	//
	// - **OSS**: OSS detection
	//
	// example:
	//
	// API
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s GetOssBucketScanStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOssBucketScanStatisticRequest) GoString() string {
	return s.String()
}

func (s *GetOssBucketScanStatisticRequest) GetBucketNameList() []*string {
	return s.BucketNameList
}

func (s *GetOssBucketScanStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOssBucketScanStatisticRequest) GetSource() *string {
	return s.Source
}

func (s *GetOssBucketScanStatisticRequest) SetBucketNameList(v []*string) *GetOssBucketScanStatisticRequest {
	s.BucketNameList = v
	return s
}

func (s *GetOssBucketScanStatisticRequest) SetResourceDirectoryAccountId(v int64) *GetOssBucketScanStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOssBucketScanStatisticRequest) SetSource(v string) *GetOssBucketScanStatisticRequest {
	s.Source = &v
	return s
}

func (s *GetOssBucketScanStatisticRequest) Validate() error {
	return dara.Validate(s)
}

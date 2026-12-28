// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshOssBucketScanInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *RefreshOssBucketScanInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *RefreshOssBucketScanInfoRequest
	GetSource() *string
}

type RefreshOssBucketScanInfoRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The business source. Valid values:
	//
	// - **OSS**: OSS
	//
	// - **NAS**: NAS
	//
	// example:
	//
	// OSS
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s RefreshOssBucketScanInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshOssBucketScanInfoRequest) GoString() string {
	return s.String()
}

func (s *RefreshOssBucketScanInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RefreshOssBucketScanInfoRequest) GetSource() *string {
	return s.Source
}

func (s *RefreshOssBucketScanInfoRequest) SetResourceDirectoryAccountId(v int64) *RefreshOssBucketScanInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RefreshOssBucketScanInfoRequest) SetSource(v string) *RefreshOssBucketScanInfoRequest {
	s.Source = &v
	return s
}

func (s *RefreshOssBucketScanInfoRequest) Validate() error {
	return dara.Validate(s)
}

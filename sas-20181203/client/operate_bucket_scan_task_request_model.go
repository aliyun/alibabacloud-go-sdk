// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateBucketScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *OperateBucketScanTaskRequest
	GetBucketName() *string
	SetOperateCode(v int32) *OperateBucketScanTaskRequest
	GetOperateCode() *int32
	SetResourceDirectoryAccountId(v int64) *OperateBucketScanTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *OperateBucketScanTaskRequest
	GetSource() *string
}

type OperateBucketScanTaskRequest struct {
	// The name of the bucket. Note: This parameter is actually required. If it is not provided, the API returns InvalidBucketName (400).
	//
	// example:
	//
	// iboxpublic****
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The operation to perform on the bucket. Valid values:
	//
	// - **1**: Cancel the scan.
	//
	// example:
	//
	// 1
	OperateCode *int32 `json:"OperateCode,omitempty" xml:"OperateCode,omitempty"`
	// The ID of the member account in the resource directory. This is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The business source. Valid values:
	//
	// - **OSS**: OSS.
	//
	// - **NAS**: NAS.
	//
	// example:
	//
	// OSS
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s OperateBucketScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateBucketScanTaskRequest) GoString() string {
	return s.String()
}

func (s *OperateBucketScanTaskRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *OperateBucketScanTaskRequest) GetOperateCode() *int32 {
	return s.OperateCode
}

func (s *OperateBucketScanTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OperateBucketScanTaskRequest) GetSource() *string {
	return s.Source
}

func (s *OperateBucketScanTaskRequest) SetBucketName(v string) *OperateBucketScanTaskRequest {
	s.BucketName = &v
	return s
}

func (s *OperateBucketScanTaskRequest) SetOperateCode(v int32) *OperateBucketScanTaskRequest {
	s.OperateCode = &v
	return s
}

func (s *OperateBucketScanTaskRequest) SetResourceDirectoryAccountId(v int64) *OperateBucketScanTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OperateBucketScanTaskRequest) SetSource(v string) *OperateBucketScanTaskRequest {
	s.Source = &v
	return s
}

func (s *OperateBucketScanTaskRequest) Validate() error {
	return dara.Validate(s)
}

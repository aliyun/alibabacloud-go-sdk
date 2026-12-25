// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBatchUploadUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMd5List(v []*string) *CreateBatchUploadUrlRequest
	GetMd5List() []*string
	SetResourceDirectoryAccountId(v int64) *CreateBatchUploadUrlRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v int32) *CreateBatchUploadUrlRequest
	GetType() *int32
}

type CreateBatchUploadUrlRequest struct {
	// The list of file MD5 hashes.
	//
	// This parameter is required.
	Md5List []*string `json:"Md5List,omitempty" xml:"Md5List,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The file type. Valid values:
	//
	// - **0**: unknown file type
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateBatchUploadUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBatchUploadUrlRequest) GoString() string {
	return s.String()
}

func (s *CreateBatchUploadUrlRequest) GetMd5List() []*string {
	return s.Md5List
}

func (s *CreateBatchUploadUrlRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateBatchUploadUrlRequest) GetType() *int32 {
	return s.Type
}

func (s *CreateBatchUploadUrlRequest) SetMd5List(v []*string) *CreateBatchUploadUrlRequest {
	s.Md5List = v
	return s
}

func (s *CreateBatchUploadUrlRequest) SetResourceDirectoryAccountId(v int64) *CreateBatchUploadUrlRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateBatchUploadUrlRequest) SetType(v int32) *CreateBatchUploadUrlRequest {
	s.Type = &v
	return s
}

func (s *CreateBatchUploadUrlRequest) Validate() error {
	return dara.Validate(s)
}

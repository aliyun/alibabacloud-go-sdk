// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomizedDictUploadInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCustomizedDictUploadInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeCustomizedDictUploadInfoRequest
	GetSourceIp() *string
}

type DescribeCustomizedDictUploadInfoRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 106.11.43.***
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeCustomizedDictUploadInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomizedDictUploadInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeCustomizedDictUploadInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCustomizedDictUploadInfoRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeCustomizedDictUploadInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeCustomizedDictUploadInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCustomizedDictUploadInfoRequest) SetSourceIp(v string) *DescribeCustomizedDictUploadInfoRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeCustomizedDictUploadInfoRequest) Validate() error {
	return dara.Validate(s)
}

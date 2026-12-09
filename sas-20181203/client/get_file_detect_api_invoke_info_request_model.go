// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileDetectApiInvokeInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetFileDetectApiInvokeInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileDetectApiInvokeInfoRequest struct {
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileDetectApiInvokeInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileDetectApiInvokeInfoRequest) GoString() string {
	return s.String()
}

func (s *GetFileDetectApiInvokeInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileDetectApiInvokeInfoRequest) SetResourceDirectoryAccountId(v int64) *GetFileDetectApiInvokeInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileDetectApiInvokeInfoRequest) Validate() error {
	return dara.Validate(s)
}

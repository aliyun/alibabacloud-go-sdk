// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomizedDictRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteCustomizedDictRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DeleteCustomizedDictRequest
	GetSourceIp() *string
}

type DeleteCustomizedDictRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 123.103.9.***
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DeleteCustomizedDictRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomizedDictRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomizedDictRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCustomizedDictRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DeleteCustomizedDictRequest) SetResourceDirectoryAccountId(v int64) *DeleteCustomizedDictRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCustomizedDictRequest) SetSourceIp(v string) *DeleteCustomizedDictRequest {
	s.SourceIp = &v
	return s
}

func (s *DeleteCustomizedDictRequest) Validate() error {
	return dara.Validate(s)
}

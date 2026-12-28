// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageEventOperationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetImageEventOperationRequest
	GetId() *int64
	SetLang(v string) *GetImageEventOperationRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetImageEventOperationRequest
	GetResourceDirectoryAccountId() *int64
}

type GetImageEventOperationRequest struct {
	// The primary key of the alert handling rule.
	//
	// example:
	//
	// 814163
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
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
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetImageEventOperationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetImageEventOperationRequest) GoString() string {
	return s.String()
}

func (s *GetImageEventOperationRequest) GetId() *int64 {
	return s.Id
}

func (s *GetImageEventOperationRequest) GetLang() *string {
	return s.Lang
}

func (s *GetImageEventOperationRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetImageEventOperationRequest) SetId(v int64) *GetImageEventOperationRequest {
	s.Id = &v
	return s
}

func (s *GetImageEventOperationRequest) SetLang(v string) *GetImageEventOperationRequest {
	s.Lang = &v
	return s
}

func (s *GetImageEventOperationRequest) SetResourceDirectoryAccountId(v int64) *GetImageEventOperationRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetImageEventOperationRequest) Validate() error {
	return dara.Validate(s)
}

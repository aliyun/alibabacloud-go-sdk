// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHoneyPotUploadPolicyInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetHoneyPotUploadPolicyInfoRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetHoneyPotUploadPolicyInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type GetHoneyPotUploadPolicyInfoRequest struct {
	// The language of the request and response messages. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetHoneyPotUploadPolicyInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHoneyPotUploadPolicyInfoRequest) GoString() string {
	return s.String()
}

func (s *GetHoneyPotUploadPolicyInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *GetHoneyPotUploadPolicyInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetHoneyPotUploadPolicyInfoRequest) SetLang(v string) *GetHoneyPotUploadPolicyInfoRequest {
	s.Lang = &v
	return s
}

func (s *GetHoneyPotUploadPolicyInfoRequest) SetResourceDirectoryAccountId(v int64) *GetHoneyPotUploadPolicyInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetHoneyPotUploadPolicyInfoRequest) Validate() error {
	return dara.Validate(s)
}

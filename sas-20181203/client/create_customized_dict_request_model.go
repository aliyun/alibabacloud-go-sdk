// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomizedDictRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *CreateCustomizedDictRequest
	GetLang() *string
	SetOverride(v bool) *CreateCustomizedDictRequest
	GetOverride() *bool
	SetResourceDirectoryAccountId(v int64) *CreateCustomizedDictRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *CreateCustomizedDictRequest
	GetSourceIp() *string
}

type CreateCustomizedDictRequest struct {
	// Specifies the language type for the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Specifies whether to overwrite the existing dictionary. Valid values:
	//
	// - true: Overwrites the existing dictionary.
	//
	// - false: Does not overwrite the existing dictionary.
	//
	// example:
	//
	// false
	Override *bool `json:"Override,omitempty" xml:"Override,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 106.11.43.***
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s CreateCustomizedDictRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomizedDictRequest) GoString() string {
	return s.String()
}

func (s *CreateCustomizedDictRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateCustomizedDictRequest) GetOverride() *bool {
	return s.Override
}

func (s *CreateCustomizedDictRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateCustomizedDictRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *CreateCustomizedDictRequest) SetLang(v string) *CreateCustomizedDictRequest {
	s.Lang = &v
	return s
}

func (s *CreateCustomizedDictRequest) SetOverride(v bool) *CreateCustomizedDictRequest {
	s.Override = &v
	return s
}

func (s *CreateCustomizedDictRequest) SetResourceDirectoryAccountId(v int64) *CreateCustomizedDictRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateCustomizedDictRequest) SetSourceIp(v string) *CreateCustomizedDictRequest {
	s.SourceIp = &v
	return s
}

func (s *CreateCustomizedDictRequest) Validate() error {
	return dara.Validate(s)
}

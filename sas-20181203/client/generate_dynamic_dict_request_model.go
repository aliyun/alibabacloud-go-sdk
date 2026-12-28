// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateDynamicDictRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArgKeywords(v string) *GenerateDynamicDictRequest
	GetArgKeywords() *string
	SetDomains(v string) *GenerateDynamicDictRequest
	GetDomains() *string
	SetNames(v string) *GenerateDynamicDictRequest
	GetNames() *string
	SetResourceDirectoryAccountId(v int64) *GenerateDynamicDictRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *GenerateDynamicDictRequest
	GetSourceIp() *string
}

type GenerateDynamicDictRequest struct {
	// The custom keywords for weak passwords.
	//
	// example:
	//
	// Admin
	ArgKeywords *string `json:"ArgKeywords,omitempty" xml:"ArgKeywords,omitempty"`
	// The custom domain names for weak passwords.
	//
	// example:
	//
	// https://www.aliyun.com
	Domains *string `json:"Domains,omitempty" xml:"Domains,omitempty"`
	// The custom company names for weak passwords.
	//
	// example:
	//
	// Alibaba
	Names *string `json:"Names,omitempty" xml:"Names,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 58.248.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s GenerateDynamicDictRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateDynamicDictRequest) GoString() string {
	return s.String()
}

func (s *GenerateDynamicDictRequest) GetArgKeywords() *string {
	return s.ArgKeywords
}

func (s *GenerateDynamicDictRequest) GetDomains() *string {
	return s.Domains
}

func (s *GenerateDynamicDictRequest) GetNames() *string {
	return s.Names
}

func (s *GenerateDynamicDictRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GenerateDynamicDictRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *GenerateDynamicDictRequest) SetArgKeywords(v string) *GenerateDynamicDictRequest {
	s.ArgKeywords = &v
	return s
}

func (s *GenerateDynamicDictRequest) SetDomains(v string) *GenerateDynamicDictRequest {
	s.Domains = &v
	return s
}

func (s *GenerateDynamicDictRequest) SetNames(v string) *GenerateDynamicDictRequest {
	s.Names = &v
	return s
}

func (s *GenerateDynamicDictRequest) SetResourceDirectoryAccountId(v int64) *GenerateDynamicDictRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GenerateDynamicDictRequest) SetSourceIp(v string) *GenerateDynamicDictRequest {
	s.SourceIp = &v
	return s
}

func (s *GenerateDynamicDictRequest) Validate() error {
	return dara.Validate(s)
}

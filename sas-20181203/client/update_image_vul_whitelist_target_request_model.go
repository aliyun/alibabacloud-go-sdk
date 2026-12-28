// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateImageVulWhitelistTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *UpdateImageVulWhitelistTargetRequest
	GetId() *int64
	SetLang(v string) *UpdateImageVulWhitelistTargetRequest
	GetLang() *string
	SetReason(v string) *UpdateImageVulWhitelistTargetRequest
	GetReason() *string
	SetResourceDirectoryAccountId(v int64) *UpdateImageVulWhitelistTargetRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *UpdateImageVulWhitelistTargetRequest
	GetSource() *string
	SetTarget(v string) *UpdateImageVulWhitelistTargetRequest
	GetTarget() *string
}

type UpdateImageVulWhitelistTargetRequest struct {
	// The ID of the vulnerability whitelist.
	//
	// example:
	//
	// 2000083
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The reason for adding the whitelist.
	//
	// example:
	//
	// ignore
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The ID of the member accounts in the resource folder. This is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source of the whitelist. Valid values:
	//
	// - **image**: image
	//
	// - **agentless**: agentless
	//
	// example:
	//
	// image
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The operation target. This parameter is in JSON format and contains the following fields:
	//
	// - **type**: the target type. Set the value to repo.
	//
	// - **target**: the target content. Format: namespace/image repository.
	//
	// example:
	//
	// {\"type\":\"repo\",\"target\":[\"sas_test/script_0209\",\"sas_test/script\"]}
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
}

func (s UpdateImageVulWhitelistTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateImageVulWhitelistTargetRequest) GoString() string {
	return s.String()
}

func (s *UpdateImageVulWhitelistTargetRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateImageVulWhitelistTargetRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateImageVulWhitelistTargetRequest) GetReason() *string {
	return s.Reason
}

func (s *UpdateImageVulWhitelistTargetRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateImageVulWhitelistTargetRequest) GetSource() *string {
	return s.Source
}

func (s *UpdateImageVulWhitelistTargetRequest) GetTarget() *string {
	return s.Target
}

func (s *UpdateImageVulWhitelistTargetRequest) SetId(v int64) *UpdateImageVulWhitelistTargetRequest {
	s.Id = &v
	return s
}

func (s *UpdateImageVulWhitelistTargetRequest) SetLang(v string) *UpdateImageVulWhitelistTargetRequest {
	s.Lang = &v
	return s
}

func (s *UpdateImageVulWhitelistTargetRequest) SetReason(v string) *UpdateImageVulWhitelistTargetRequest {
	s.Reason = &v
	return s
}

func (s *UpdateImageVulWhitelistTargetRequest) SetResourceDirectoryAccountId(v int64) *UpdateImageVulWhitelistTargetRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateImageVulWhitelistTargetRequest) SetSource(v string) *UpdateImageVulWhitelistTargetRequest {
	s.Source = &v
	return s
}

func (s *UpdateImageVulWhitelistTargetRequest) SetTarget(v string) *UpdateImageVulWhitelistTargetRequest {
	s.Target = &v
	return s
}

func (s *UpdateImageVulWhitelistTargetRequest) Validate() error {
	return dara.Validate(s)
}

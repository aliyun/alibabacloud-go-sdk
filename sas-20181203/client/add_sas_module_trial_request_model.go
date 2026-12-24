// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSasModuleTrialRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *AddSasModuleTrialRequest
	GetLang() *string
	SetModuleCode(v string) *AddSasModuleTrialRequest
	GetModuleCode() *string
	SetResourceDirectoryAccountId(v int64) *AddSasModuleTrialRequest
	GetResourceDirectoryAccountId() *int64
}

type AddSasModuleTrialRequest struct {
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
	// The module code. Valid values:
	//
	// - **vulFix**: Vulnerability fixing.
	//
	// - **cloudSiem**: Threat analysis and response.
	//
	// example:
	//
	// vulFix
	ModuleCode *string `json:"ModuleCode,omitempty" xml:"ModuleCode,omitempty"`
	// The ID of the member accounts (Alibaba Cloud accounts) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s AddSasModuleTrialRequest) String() string {
	return dara.Prettify(s)
}

func (s AddSasModuleTrialRequest) GoString() string {
	return s.String()
}

func (s *AddSasModuleTrialRequest) GetLang() *string {
	return s.Lang
}

func (s *AddSasModuleTrialRequest) GetModuleCode() *string {
	return s.ModuleCode
}

func (s *AddSasModuleTrialRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddSasModuleTrialRequest) SetLang(v string) *AddSasModuleTrialRequest {
	s.Lang = &v
	return s
}

func (s *AddSasModuleTrialRequest) SetModuleCode(v string) *AddSasModuleTrialRequest {
	s.ModuleCode = &v
	return s
}

func (s *AddSasModuleTrialRequest) SetResourceDirectoryAccountId(v int64) *AddSasModuleTrialRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddSasModuleTrialRequest) Validate() error {
	return dara.Validate(s)
}

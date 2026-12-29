// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyVulConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyVulConfigRequest
	GetClientToken() *string
	SetConfig(v string) *ModifyVulConfigRequest
	GetConfig() *string
	SetDryRun(v bool) *ModifyVulConfigRequest
	GetDryRun() *bool
	SetResourceDirectoryAccountId(v string) *ModifyVulConfigRequest
	GetResourceDirectoryAccountId() *string
	SetType(v string) *ModifyVulConfigRequest
	GetType() *string
}

type ModifyVulConfigRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use different tokens for different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to enable or disable vulnerability detection. Valid values:
	//
	// - **on**: Enables vulnerability detection.
	//
	// - **off**: Disables vulnerability detection.
	//
	// > If the type is real risk, valid values:
	//
	// > - **real**: Real-risk vulnerabilities.
	//
	// > - **all**: All vulnerabilities.
	//
	// example:
	//
	// on
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - true: Performs only a dry run and does not perform the actual operation.
	//
	// - false: Performs the actual operation.
	DryRun                     *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of vulnerability to modify. Valid values:
	//
	// - **cve**: Linux vulnerability.
	//
	// - **sys**: Windows vulnerability.
	//
	// - **cms**: Web-CMS vulnerability.
	//
	// - **emg**: Emergency vulnerability.
	//
	// - **app**: Application vulnerability.
	//
	// - **yum**: YUM/APT source configuration.
	//
	// - **scanMode**: Real risk.
	//
	// example:
	//
	// cve
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyVulConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyVulConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyVulConfigRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyVulConfigRequest) GetConfig() *string {
	return s.Config
}

func (s *ModifyVulConfigRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyVulConfigRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyVulConfigRequest) GetType() *string {
	return s.Type
}

func (s *ModifyVulConfigRequest) SetClientToken(v string) *ModifyVulConfigRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyVulConfigRequest) SetConfig(v string) *ModifyVulConfigRequest {
	s.Config = &v
	return s
}

func (s *ModifyVulConfigRequest) SetDryRun(v bool) *ModifyVulConfigRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyVulConfigRequest) SetResourceDirectoryAccountId(v string) *ModifyVulConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyVulConfigRequest) SetType(v string) *ModifyVulConfigRequest {
	s.Type = &v
	return s
}

func (s *ModifyVulConfigRequest) Validate() error {
	return dara.Validate(s)
}

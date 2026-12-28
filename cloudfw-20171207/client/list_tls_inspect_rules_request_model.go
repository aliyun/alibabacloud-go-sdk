// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTlsInspectRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssociationStatus(v string) *ListTlsInspectRulesRequest
	GetAssociationStatus() *string
	SetCurrentPage(v int32) *ListTlsInspectRulesRequest
	GetCurrentPage() *int32
	SetInspectMode(v string) *ListTlsInspectRulesRequest
	GetInspectMode() *string
	SetPageSize(v int32) *ListTlsInspectRulesRequest
	GetPageSize() *int32
	SetSource(v string) *ListTlsInspectRulesRequest
	GetSource() *string
	SetTlsInspectRuleDescription(v string) *ListTlsInspectRulesRequest
	GetTlsInspectRuleDescription() *string
	SetTlsInspectRuleId(v string) *ListTlsInspectRulesRequest
	GetTlsInspectRuleId() *string
	SetTlsInspectRuleName(v string) *ListTlsInspectRulesRequest
	GetTlsInspectRuleName() *string
	SetTlsInspectRuleStatus(v string) *ListTlsInspectRulesRequest
	GetTlsInspectRuleStatus() *string
	SetTlsInspectScopeId(v string) *ListTlsInspectRulesRequest
	GetTlsInspectScopeId() *string
}

type ListTlsInspectRulesRequest struct {
	// The association status of the firewall for the TLS inspection policy. Valid values:
	//
	// - **associated**: Associated.
	//
	// - **unassociated**: Unassociated.
	//
	// example:
	//
	// associated
	AssociationStatus *string `json:"AssociationStatus,omitempty" xml:"AssociationStatus,omitempty"`
	// The page number for the paging query. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The TLS inspection mode. Valid values:
	//
	// - **offload**: TLS offload decryption inspection (default).
	//
	// - **certOnly**: Certificate inspection only. Service traffic is not decrypted.
	//
	// example:
	//
	// offload
	InspectMode *string `json:"InspectMode,omitempty" xml:"InspectMode,omitempty"`
	// The settings for the number of entries to return per page in a paging query.
	//
	// Default value: 20, which indicates 20 entries per page. Maximum value: 50.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The source address for TLS inspection.
	//
	// example:
	//
	// 1.2.3.*
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The description of the TLS inspection policy. The description can be up to 256 characters in length.
	//
	// example:
	//
	// Description1
	TlsInspectRuleDescription *string `json:"TlsInspectRuleDescription,omitempty" xml:"TlsInspectRuleDescription,omitempty"`
	// The ID of the TLS inspection policy.
	//
	// example:
	//
	// tir-ed0db721f*****ab262
	TlsInspectRuleId *string `json:"TlsInspectRuleId,omitempty" xml:"TlsInspectRuleId,omitempty"`
	// Policy Name of the TLS inspection policy. Policy Name can be up to 256 characters in length.
	//
	// example:
	//
	// Name1
	TlsInspectRuleName *string `json:"TlsInspectRuleName,omitempty" xml:"TlsInspectRuleName,omitempty"`
	// The status of the TLS inspection policy. Valid values:
	//
	// - **enabled**: Enabled.
	//
	// - **disabled**: Disabled.
	//
	// example:
	//
	// enabled
	TlsInspectRuleStatus *string `json:"TlsInspectRuleStatus,omitempty" xml:"TlsInspectRuleStatus,omitempty"`
	// The ID of the TLS inspection scope.
	//
	// example:
	//
	// tis-861a86c******82d4
	TlsInspectScopeId *string `json:"TlsInspectScopeId,omitempty" xml:"TlsInspectScopeId,omitempty"`
}

func (s ListTlsInspectRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTlsInspectRulesRequest) GoString() string {
	return s.String()
}

func (s *ListTlsInspectRulesRequest) GetAssociationStatus() *string {
	return s.AssociationStatus
}

func (s *ListTlsInspectRulesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListTlsInspectRulesRequest) GetInspectMode() *string {
	return s.InspectMode
}

func (s *ListTlsInspectRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTlsInspectRulesRequest) GetSource() *string {
	return s.Source
}

func (s *ListTlsInspectRulesRequest) GetTlsInspectRuleDescription() *string {
	return s.TlsInspectRuleDescription
}

func (s *ListTlsInspectRulesRequest) GetTlsInspectRuleId() *string {
	return s.TlsInspectRuleId
}

func (s *ListTlsInspectRulesRequest) GetTlsInspectRuleName() *string {
	return s.TlsInspectRuleName
}

func (s *ListTlsInspectRulesRequest) GetTlsInspectRuleStatus() *string {
	return s.TlsInspectRuleStatus
}

func (s *ListTlsInspectRulesRequest) GetTlsInspectScopeId() *string {
	return s.TlsInspectScopeId
}

func (s *ListTlsInspectRulesRequest) SetAssociationStatus(v string) *ListTlsInspectRulesRequest {
	s.AssociationStatus = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetCurrentPage(v int32) *ListTlsInspectRulesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetInspectMode(v string) *ListTlsInspectRulesRequest {
	s.InspectMode = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetPageSize(v int32) *ListTlsInspectRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetSource(v string) *ListTlsInspectRulesRequest {
	s.Source = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetTlsInspectRuleDescription(v string) *ListTlsInspectRulesRequest {
	s.TlsInspectRuleDescription = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetTlsInspectRuleId(v string) *ListTlsInspectRulesRequest {
	s.TlsInspectRuleId = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetTlsInspectRuleName(v string) *ListTlsInspectRulesRequest {
	s.TlsInspectRuleName = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetTlsInspectRuleStatus(v string) *ListTlsInspectRulesRequest {
	s.TlsInspectRuleStatus = &v
	return s
}

func (s *ListTlsInspectRulesRequest) SetTlsInspectScopeId(v string) *ListTlsInspectRulesRequest {
	s.TlsInspectScopeId = &v
	return s
}

func (s *ListTlsInspectRulesRequest) Validate() error {
	return dara.Validate(s)
}

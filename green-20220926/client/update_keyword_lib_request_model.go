// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKeywordLibRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDistanceEnabled(v bool) *UpdateKeywordLibRequest
	GetDistanceEnabled() *bool
	SetDistanceValue(v int32) *UpdateKeywordLibRequest
	GetDistanceValue() *int32
	SetLibId(v string) *UpdateKeywordLibRequest
	GetLibId() *string
	SetLibName(v string) *UpdateKeywordLibRequest
	GetLibName() *string
	SetMatchMode(v string) *UpdateKeywordLibRequest
	GetMatchMode() *string
	SetRegionId(v string) *UpdateKeywordLibRequest
	GetRegionId() *string
	SetTenantCode(v string) *UpdateKeywordLibRequest
	GetTenantCode() *string
}

type UpdateKeywordLibRequest struct {
	// Specifies whether to enable the distance limit for combined words. If this parameter is not specified, the configuration is not modified.
	DistanceEnabled *bool `json:"DistanceEnabled,omitempty" xml:"DistanceEnabled,omitempty"`
	// The distance between combined words, which is the maximum number of characters allowed between keywords in a combined word (&). Valid values: 1 to 20000. This parameter takes effect only when DistanceEnabled is set to true. If this parameter is not specified, the configuration is not modified.
	//
	// example:
	//
	// 20
	DistanceValue *int32 `json:"DistanceValue,omitempty" xml:"DistanceValue,omitempty"`
	// The ID of the keyword library.
	//
	// example:
	//
	// custom_6.2193748597
	LibId *string `json:"LibId,omitempty" xml:"LibId,omitempty"`
	// The name of the keyword library.
	//
	// example:
	//
	// Test library
	LibName *string `json:"LibName,omitempty" xml:"LibName,omitempty"`
	// The matching mode of the keyword library. A value of sentence indicates exact match, where a hit occurs only when the text is exactly the same as the keyword. A value of contain indicates inclusion match, where a hit occurs when the text contains the keyword. If this parameter is not specified, the configuration is not modified. The default value is contain.
	//
	// example:
	//
	// contain
	MatchMode *string `json:"MatchMode,omitempty" xml:"MatchMode,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The tenant code.
	//
	// - desensitize: desensitization library.
	//
	// example:
	//
	// desensitize
	TenantCode *string `json:"TenantCode,omitempty" xml:"TenantCode,omitempty"`
}

func (s UpdateKeywordLibRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKeywordLibRequest) GoString() string {
	return s.String()
}

func (s *UpdateKeywordLibRequest) GetDistanceEnabled() *bool {
	return s.DistanceEnabled
}

func (s *UpdateKeywordLibRequest) GetDistanceValue() *int32 {
	return s.DistanceValue
}

func (s *UpdateKeywordLibRequest) GetLibId() *string {
	return s.LibId
}

func (s *UpdateKeywordLibRequest) GetLibName() *string {
	return s.LibName
}

func (s *UpdateKeywordLibRequest) GetMatchMode() *string {
	return s.MatchMode
}

func (s *UpdateKeywordLibRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateKeywordLibRequest) GetTenantCode() *string {
	return s.TenantCode
}

func (s *UpdateKeywordLibRequest) SetDistanceEnabled(v bool) *UpdateKeywordLibRequest {
	s.DistanceEnabled = &v
	return s
}

func (s *UpdateKeywordLibRequest) SetDistanceValue(v int32) *UpdateKeywordLibRequest {
	s.DistanceValue = &v
	return s
}

func (s *UpdateKeywordLibRequest) SetLibId(v string) *UpdateKeywordLibRequest {
	s.LibId = &v
	return s
}

func (s *UpdateKeywordLibRequest) SetLibName(v string) *UpdateKeywordLibRequest {
	s.LibName = &v
	return s
}

func (s *UpdateKeywordLibRequest) SetMatchMode(v string) *UpdateKeywordLibRequest {
	s.MatchMode = &v
	return s
}

func (s *UpdateKeywordLibRequest) SetRegionId(v string) *UpdateKeywordLibRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateKeywordLibRequest) SetTenantCode(v string) *UpdateKeywordLibRequest {
	s.TenantCode = &v
	return s
}

func (s *UpdateKeywordLibRequest) Validate() error {
	return dara.Validate(s)
}

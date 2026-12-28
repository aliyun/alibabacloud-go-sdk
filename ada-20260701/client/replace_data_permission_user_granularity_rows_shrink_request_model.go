// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceDataPermissionUserGranularityRowsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomerUserId(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest
	GetCustomerUserId() *string
	SetGranularityId(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest
	GetGranularityId() *string
	SetIntegrationId(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest
	GetIntegrationId() *string
	SetRowsShrink(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest
	GetRowsShrink() *string
}

type ReplaceDataPermissionUserGranularityRowsShrinkRequest struct {
	// Required. The ID of the business system user whose authorization data is to be overwritten.
	//
	// This parameter is required.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// Required. The ID of the target permission granularity.
	//
	// This parameter is required.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// Optional. If specified, additionally verifies the ownership relationship between the permission granularity and the permission integration.
	//
	// example:
	//
	// dpint_01j8example001
	IntegrationId *string `json:"IntegrationId,omitempty" xml:"IntegrationId,omitempty"`
	// Required. A JSON array that supports 0 to 2,000 rows per request. Each item contains dimensions (a key-value object for each permission dimension) and an optional remark. Passing an empty array clears all authorizations for the user at this granularity.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"Dimensions":{"region_code":"华东","brand_id":1001},"Remark":"华东大区全品牌"}]
	RowsShrink *string `json:"Rows,omitempty" xml:"Rows,omitempty"`
}

func (s ReplaceDataPermissionUserGranularityRowsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceDataPermissionUserGranularityRowsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) GetRowsShrink() *string {
	return s.RowsShrink
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) SetCustomerUserId(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest {
	s.CustomerUserId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) SetGranularityId(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest {
	s.GranularityId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) SetIntegrationId(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest {
	s.IntegrationId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) SetRowsShrink(v string) *ReplaceDataPermissionUserGranularityRowsShrinkRequest {
	s.RowsShrink = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpsertDataPermissionGranularityRowsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGranularityId(v string) *UpsertDataPermissionGranularityRowsShrinkRequest
	GetGranularityId() *string
	SetIntegrationId(v string) *UpsertDataPermissionGranularityRowsShrinkRequest
	GetIntegrationId() *string
	SetRowsShrink(v string) *UpsertDataPermissionGranularityRowsShrinkRequest
	GetRowsShrink() *string
}

type UpsertDataPermissionGranularityRowsShrinkRequest struct {
	// The ID of the target permission granularity. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The ID of the permission integration. This parameter is optional. If specified, the server additionally verifies the ownership relationship between the permission granularity and the permission integration.
	//
	// example:
	//
	// dpint_01j8example001
	IntegrationId *string `json:"IntegrationId,omitempty" xml:"IntegrationId,omitempty"`
	// The JSON array of authorization data rows to be written. This parameter is required. A single request supports 1 to 1,000 rows. Each item includes the customer user ID, dimensions (the key-value object for permission dimensions), and an optional remark.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"CustomerUserId":"emp_001","Dimensions":{"region_code":"华东","brand_id":1001},"Remark":"华东大区门店授权"}]
	RowsShrink *string `json:"Rows,omitempty" xml:"Rows,omitempty"`
}

func (s UpsertDataPermissionGranularityRowsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpsertDataPermissionGranularityRowsShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) GetRowsShrink() *string {
	return s.RowsShrink
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) SetGranularityId(v string) *UpsertDataPermissionGranularityRowsShrinkRequest {
	s.GranularityId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) SetIntegrationId(v string) *UpsertDataPermissionGranularityRowsShrinkRequest {
	s.IntegrationId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) SetRowsShrink(v string) *UpsertDataPermissionGranularityRowsShrinkRequest {
	s.RowsShrink = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataPermissionGranularityRowsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomerUserIdsShrink(v string) *DeleteDataPermissionGranularityRowsShrinkRequest
	GetCustomerUserIdsShrink() *string
	SetGranularityId(v string) *DeleteDataPermissionGranularityRowsShrinkRequest
	GetGranularityId() *string
	SetIntegrationId(v string) *DeleteDataPermissionGranularityRowsShrinkRequest
	GetIntegrationId() *string
	SetRowsShrink(v string) *DeleteDataPermissionGranularityRowsShrinkRequest
	GetRowsShrink() *string
}

type DeleteDataPermissionGranularityRowsShrinkRequest struct {
	// Optional. A JSON string array. Clears all authorization data for the specified business system user IDs. You must provide at least one of this parameter and Rows.
	//
	// example:
	//
	// ["emp_001","emp_002"]
	CustomerUserIdsShrink *string `json:"CustomerUserIds,omitempty" xml:"CustomerUserIds,omitempty"`
	// Required. The ID of the target permission granularity.
	//
	// This parameter is required.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// Optional. If provided, the server additionally verifies the ownership relationship between the permission granularity and the permission integration.
	//
	// example:
	//
	// dpint_01j8example001
	IntegrationId *string `json:"IntegrationId,omitempty" xml:"IntegrationId,omitempty"`
	// Optional. A JSON array where each item contains customer_user_id and dimensions. You must provide at least one of this parameter and CustomerUserIds.
	//
	// example:
	//
	// [{"CustomerUserId":"emp_001","Dimensions":{"region_code":"华东","brand_id":1001}}]
	RowsShrink *string `json:"Rows,omitempty" xml:"Rows,omitempty"`
}

func (s DeleteDataPermissionGranularityRowsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataPermissionGranularityRowsShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) GetCustomerUserIdsShrink() *string {
	return s.CustomerUserIdsShrink
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) GetRowsShrink() *string {
	return s.RowsShrink
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) SetCustomerUserIdsShrink(v string) *DeleteDataPermissionGranularityRowsShrinkRequest {
	s.CustomerUserIdsShrink = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) SetGranularityId(v string) *DeleteDataPermissionGranularityRowsShrinkRequest {
	s.GranularityId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) SetIntegrationId(v string) *DeleteDataPermissionGranularityRowsShrinkRequest {
	s.IntegrationId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) SetRowsShrink(v string) *DeleteDataPermissionGranularityRowsShrinkRequest {
	s.RowsShrink = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

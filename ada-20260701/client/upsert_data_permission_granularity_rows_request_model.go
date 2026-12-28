// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpsertDataPermissionGranularityRowsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGranularityId(v string) *UpsertDataPermissionGranularityRowsRequest
	GetGranularityId() *string
	SetIntegrationId(v string) *UpsertDataPermissionGranularityRowsRequest
	GetIntegrationId() *string
	SetRows(v []*UpsertDataPermissionGranularityRowsRequestRows) *UpsertDataPermissionGranularityRowsRequest
	GetRows() []*UpsertDataPermissionGranularityRowsRequestRows
}

type UpsertDataPermissionGranularityRowsRequest struct {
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
	Rows []*UpsertDataPermissionGranularityRowsRequestRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
}

func (s UpsertDataPermissionGranularityRowsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpsertDataPermissionGranularityRowsRequest) GoString() string {
	return s.String()
}

func (s *UpsertDataPermissionGranularityRowsRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *UpsertDataPermissionGranularityRowsRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *UpsertDataPermissionGranularityRowsRequest) GetRows() []*UpsertDataPermissionGranularityRowsRequestRows {
	return s.Rows
}

func (s *UpsertDataPermissionGranularityRowsRequest) SetGranularityId(v string) *UpsertDataPermissionGranularityRowsRequest {
	s.GranularityId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsRequest) SetIntegrationId(v string) *UpsertDataPermissionGranularityRowsRequest {
	s.IntegrationId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsRequest) SetRows(v []*UpsertDataPermissionGranularityRowsRequestRows) *UpsertDataPermissionGranularityRowsRequest {
	s.Rows = v
	return s
}

func (s *UpsertDataPermissionGranularityRowsRequest) Validate() error {
	if s.Rows != nil {
		for _, item := range s.Rows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpsertDataPermissionGranularityRowsRequestRows struct {
	// The user identifier in the business system. This parameter is required. The value must be 1 to 256 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// The key-value object for permission dimensions. This parameter is required. It contains all permission dimension codes for the permission granularity and the corresponding authorization values. Text and 64-bit integers are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"region_code":"华东","brand_id":1001}
	Dimensions map[string]interface{} `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// The remark. This parameter is optional. It is used for list display and search positioning, and does not participate in permission filtering. The value can be up to 256 characters in length.
	//
	// example:
	//
	// Store authorization for the East China region
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
}

func (s UpsertDataPermissionGranularityRowsRequestRows) String() string {
	return dara.Prettify(s)
}

func (s UpsertDataPermissionGranularityRowsRequestRows) GoString() string {
	return s.String()
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) GetDimensions() map[string]interface{} {
	return s.Dimensions
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) GetRemark() *string {
	return s.Remark
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) SetCustomerUserId(v string) *UpsertDataPermissionGranularityRowsRequestRows {
	s.CustomerUserId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) SetDimensions(v map[string]interface{}) *UpsertDataPermissionGranularityRowsRequestRows {
	s.Dimensions = v
	return s
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) SetRemark(v string) *UpsertDataPermissionGranularityRowsRequestRows {
	s.Remark = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsRequestRows) Validate() error {
	return dara.Validate(s)
}

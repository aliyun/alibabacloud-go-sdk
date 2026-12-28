// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceDataPermissionUserGranularityRowsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomerUserId(v string) *ReplaceDataPermissionUserGranularityRowsRequest
	GetCustomerUserId() *string
	SetGranularityId(v string) *ReplaceDataPermissionUserGranularityRowsRequest
	GetGranularityId() *string
	SetIntegrationId(v string) *ReplaceDataPermissionUserGranularityRowsRequest
	GetIntegrationId() *string
	SetRows(v []*ReplaceDataPermissionUserGranularityRowsRequestRows) *ReplaceDataPermissionUserGranularityRowsRequest
	GetRows() []*ReplaceDataPermissionUserGranularityRowsRequestRows
}

type ReplaceDataPermissionUserGranularityRowsRequest struct {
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
	Rows []*ReplaceDataPermissionUserGranularityRowsRequestRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
}

func (s ReplaceDataPermissionUserGranularityRowsRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceDataPermissionUserGranularityRowsRequest) GoString() string {
	return s.String()
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) GetRows() []*ReplaceDataPermissionUserGranularityRowsRequestRows {
	return s.Rows
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) SetCustomerUserId(v string) *ReplaceDataPermissionUserGranularityRowsRequest {
	s.CustomerUserId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) SetGranularityId(v string) *ReplaceDataPermissionUserGranularityRowsRequest {
	s.GranularityId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) SetIntegrationId(v string) *ReplaceDataPermissionUserGranularityRowsRequest {
	s.IntegrationId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) SetRows(v []*ReplaceDataPermissionUserGranularityRowsRequestRows) *ReplaceDataPermissionUserGranularityRowsRequest {
	s.Rows = v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsRequest) Validate() error {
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

type ReplaceDataPermissionUserGranularityRowsRequestRows struct {
	// Required. Contains all permission dimension codes for the permission granularity and the corresponding authorization values. Text and 64-bit integers are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"region_code":"华东","brand_id":1001}
	Dimensions map[string]interface{} `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// Optional. Used for list display and search. It is not used for permission filtering. Maximum length: 256 characters.
	//
	// example:
	//
	// All brands in East China region
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
}

func (s ReplaceDataPermissionUserGranularityRowsRequestRows) String() string {
	return dara.Prettify(s)
}

func (s ReplaceDataPermissionUserGranularityRowsRequestRows) GoString() string {
	return s.String()
}

func (s *ReplaceDataPermissionUserGranularityRowsRequestRows) GetDimensions() map[string]interface{} {
	return s.Dimensions
}

func (s *ReplaceDataPermissionUserGranularityRowsRequestRows) GetRemark() *string {
	return s.Remark
}

func (s *ReplaceDataPermissionUserGranularityRowsRequestRows) SetDimensions(v map[string]interface{}) *ReplaceDataPermissionUserGranularityRowsRequestRows {
	s.Dimensions = v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsRequestRows) SetRemark(v string) *ReplaceDataPermissionUserGranularityRowsRequestRows {
	s.Remark = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsRequestRows) Validate() error {
	return dara.Validate(s)
}

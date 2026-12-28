// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataPermissionGranularityRowsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomerUserIds(v []*string) *DeleteDataPermissionGranularityRowsRequest
	GetCustomerUserIds() []*string
	SetGranularityId(v string) *DeleteDataPermissionGranularityRowsRequest
	GetGranularityId() *string
	SetIntegrationId(v string) *DeleteDataPermissionGranularityRowsRequest
	GetIntegrationId() *string
	SetRows(v []*DeleteDataPermissionGranularityRowsRequestRows) *DeleteDataPermissionGranularityRowsRequest
	GetRows() []*DeleteDataPermissionGranularityRowsRequestRows
}

type DeleteDataPermissionGranularityRowsRequest struct {
	// Optional. A JSON string array. Clears all authorization data for the specified business system user IDs. You must provide at least one of this parameter and Rows.
	//
	// example:
	//
	// ["emp_001","emp_002"]
	CustomerUserIds []*string `json:"CustomerUserIds,omitempty" xml:"CustomerUserIds,omitempty" type:"Repeated"`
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
	Rows []*DeleteDataPermissionGranularityRowsRequestRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
}

func (s DeleteDataPermissionGranularityRowsRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataPermissionGranularityRowsRequest) GoString() string {
	return s.String()
}

func (s *DeleteDataPermissionGranularityRowsRequest) GetCustomerUserIds() []*string {
	return s.CustomerUserIds
}

func (s *DeleteDataPermissionGranularityRowsRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *DeleteDataPermissionGranularityRowsRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *DeleteDataPermissionGranularityRowsRequest) GetRows() []*DeleteDataPermissionGranularityRowsRequestRows {
	return s.Rows
}

func (s *DeleteDataPermissionGranularityRowsRequest) SetCustomerUserIds(v []*string) *DeleteDataPermissionGranularityRowsRequest {
	s.CustomerUserIds = v
	return s
}

func (s *DeleteDataPermissionGranularityRowsRequest) SetGranularityId(v string) *DeleteDataPermissionGranularityRowsRequest {
	s.GranularityId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsRequest) SetIntegrationId(v string) *DeleteDataPermissionGranularityRowsRequest {
	s.IntegrationId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsRequest) SetRows(v []*DeleteDataPermissionGranularityRowsRequestRows) *DeleteDataPermissionGranularityRowsRequest {
	s.Rows = v
	return s
}

func (s *DeleteDataPermissionGranularityRowsRequest) Validate() error {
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

type DeleteDataPermissionGranularityRowsRequestRows struct {
	// Required. The ID of the business system user to whom the authorization record to be deleted belongs. The length is 1 to 256 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// Required. The complete permission dimension key-value pairs corresponding to the authorization record to be deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"region_code":"华东","brand_id":1001}
	Dimensions map[string]interface{} `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
}

func (s DeleteDataPermissionGranularityRowsRequestRows) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataPermissionGranularityRowsRequestRows) GoString() string {
	return s.String()
}

func (s *DeleteDataPermissionGranularityRowsRequestRows) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *DeleteDataPermissionGranularityRowsRequestRows) GetDimensions() map[string]interface{} {
	return s.Dimensions
}

func (s *DeleteDataPermissionGranularityRowsRequestRows) SetCustomerUserId(v string) *DeleteDataPermissionGranularityRowsRequestRows {
	s.CustomerUserId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsRequestRows) SetDimensions(v map[string]interface{}) *DeleteDataPermissionGranularityRowsRequestRows {
	s.Dimensions = v
	return s
}

func (s *DeleteDataPermissionGranularityRowsRequestRows) Validate() error {
	return dara.Validate(s)
}

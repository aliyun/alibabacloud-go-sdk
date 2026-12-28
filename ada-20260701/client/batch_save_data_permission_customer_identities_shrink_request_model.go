// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSaveDataPermissionCustomerIdentitiesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindingsShrink(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest
	GetBindingsShrink() *string
	SetConnectorId(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest
	GetConnectorId() *string
	SetIntegrationId(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest
	GetIntegrationId() *string
	SetUserSourceId(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest
	GetUserSourceId() *string
}

type BatchSaveDataPermissionCustomerIdentitiesShrinkRequest struct {
	// The identity mapping list. This parameter is required and must be a JSON array containing 1 to 500 items. Each item includes principal_type, principal_id, and customer_user_id. An empty string for customer_user_id indicates that the binding is cleared.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"EmployeeId":"084102","CustomerUserId":"emp_001"},{"Email":"lisi@example.com","CustomerUserId":"emp_002"}]
	BindingsShrink *string `json:"Bindings,omitempty" xml:"Bindings,omitempty"`
	// The connector ID. Specify either this parameter or IntegrationId.
	//
	// example:
	//
	// conn_01j8example001
	ConnectorId *string `json:"ConnectorId,omitempty" xml:"ConnectorId,omitempty"`
	// The permission integration ID. Specify either this parameter or ConnectorId.
	//
	// example:
	//
	// dpint_01j8example001
	IntegrationId *string `json:"IntegrationId,omitempty" xml:"IntegrationId,omitempty"`
	// The business identity system ID. This parameter is optional. If omitted, the default business identity system of the current database is used.
	//
	// example:
	//
	// dpus_01j8example001
	UserSourceId *string `json:"UserSourceId,omitempty" xml:"UserSourceId,omitempty"`
}

func (s BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) GetBindingsShrink() *string {
	return s.BindingsShrink
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) GetConnectorId() *string {
	return s.ConnectorId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) GetUserSourceId() *string {
	return s.UserSourceId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) SetBindingsShrink(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest {
	s.BindingsShrink = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) SetConnectorId(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest {
	s.ConnectorId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) SetIntegrationId(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest {
	s.IntegrationId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) SetUserSourceId(v string) *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest {
	s.UserSourceId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesShrinkRequest) Validate() error {
	return dara.Validate(s)
}

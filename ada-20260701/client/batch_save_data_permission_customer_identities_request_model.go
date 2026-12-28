// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSaveDataPermissionCustomerIdentitiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindings(v []*BatchSaveDataPermissionCustomerIdentitiesRequestBindings) *BatchSaveDataPermissionCustomerIdentitiesRequest
	GetBindings() []*BatchSaveDataPermissionCustomerIdentitiesRequestBindings
	SetConnectorId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequest
	GetConnectorId() *string
	SetIntegrationId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequest
	GetIntegrationId() *string
	SetUserSourceId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequest
	GetUserSourceId() *string
}

type BatchSaveDataPermissionCustomerIdentitiesRequest struct {
	// The identity mapping list. This parameter is required and must be a JSON array containing 1 to 500 items. Each item includes principal_type, principal_id, and customer_user_id. An empty string for customer_user_id indicates that the binding is cleared.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"EmployeeId":"084102","CustomerUserId":"emp_001"},{"Email":"lisi@example.com","CustomerUserId":"emp_002"}]
	Bindings []*BatchSaveDataPermissionCustomerIdentitiesRequestBindings `json:"Bindings,omitempty" xml:"Bindings,omitempty" type:"Repeated"`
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

func (s BatchSaveDataPermissionCustomerIdentitiesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchSaveDataPermissionCustomerIdentitiesRequest) GoString() string {
	return s.String()
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) GetBindings() []*BatchSaveDataPermissionCustomerIdentitiesRequestBindings {
	return s.Bindings
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) GetConnectorId() *string {
	return s.ConnectorId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) GetUserSourceId() *string {
	return s.UserSourceId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) SetBindings(v []*BatchSaveDataPermissionCustomerIdentitiesRequestBindings) *BatchSaveDataPermissionCustomerIdentitiesRequest {
	s.Bindings = v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) SetConnectorId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequest {
	s.ConnectorId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) SetIntegrationId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequest {
	s.IntegrationId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) SetUserSourceId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequest {
	s.UserSourceId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequest) Validate() error {
	if s.Bindings != nil {
		for _, item := range s.Bindings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchSaveDataPermissionCustomerIdentitiesRequestBindings struct {
	// The business system user ID. The user ID in the target business system. In MaxCompute or DLF scenarios, you can pass the execution RAM role name or ARN. If this parameter is omitted or an empty string is passed, the binding is cleared.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// The enterprise email address. Specify exactly one of this parameter, EmployeeId, or PrincipalId. Identifies the member by the unique enterprise email address associated within the tenant.
	//
	// example:
	//
	// zhangsan@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The enterprise employee ID. Specify exactly one of this parameter, Email, or PrincipalId. Identifies the member by the unique enterprise employee ID associated within the tenant.
	//
	// example:
	//
	// 084102
	EmployeeId *string `json:"EmployeeId,omitempty" xml:"EmployeeId,omitempty"`
	// The principal ID. Specify exactly one of this parameter, EmployeeId, or Email. This parameter serves as the ultimate fallback identifier. It represents the stable principal_id of the member in ADA or the Alibaba Cloud RAM principal ID.
	//
	// example:
	//
	// ada-1000000000000001
	PrincipalId *string `json:"PrincipalId,omitempty" xml:"PrincipalId,omitempty"`
	// The principal type. This parameter is optional. Default value: User. Valid values: User and RamRole. RamRole can only be used with PrincipalId.
	//
	// example:
	//
	// User
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s BatchSaveDataPermissionCustomerIdentitiesRequestBindings) String() string {
	return dara.Prettify(s)
}

func (s BatchSaveDataPermissionCustomerIdentitiesRequestBindings) GoString() string {
	return s.String()
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) GetEmail() *string {
	return s.Email
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) GetEmployeeId() *string {
	return s.EmployeeId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) GetPrincipalId() *string {
	return s.PrincipalId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) SetCustomerUserId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequestBindings {
	s.CustomerUserId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) SetEmail(v string) *BatchSaveDataPermissionCustomerIdentitiesRequestBindings {
	s.Email = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) SetEmployeeId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequestBindings {
	s.EmployeeId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) SetPrincipalId(v string) *BatchSaveDataPermissionCustomerIdentitiesRequestBindings {
	s.PrincipalId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) SetPrincipalType(v string) *BatchSaveDataPermissionCustomerIdentitiesRequestBindings {
	s.PrincipalType = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesRequestBindings) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataPermissionCustomerIdentitiesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*ListDataPermissionCustomerIdentitiesResponseBodyItems) *ListDataPermissionCustomerIdentitiesResponseBody
	GetItems() []*ListDataPermissionCustomerIdentitiesResponseBodyItems
	SetMaxResults(v int32) *ListDataPermissionCustomerIdentitiesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListDataPermissionCustomerIdentitiesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListDataPermissionCustomerIdentitiesResponseBody
	GetRequestId() *string
	SetSummary(v *ListDataPermissionCustomerIdentitiesResponseBodySummary) *ListDataPermissionCustomerIdentitiesResponseBody
	GetSummary() *ListDataPermissionCustomerIdentitiesResponseBodySummary
}

type ListDataPermissionCustomerIdentitiesResponseBody struct {
	// The array of member identity mappings and the number of authorized tables.
	//
	// example:
	//
	// [{"PrincipalType":"User","PrincipalId":"ada-1000000000000001","DisplayName":"张三","EmployeeId":"084102","Email":"zhangsan@example.com","DepartmentNames":["华东销售部"],"EngineUser":"ada_u_01j8example001","UserSourceId":"dpus_01j8example001","CustomerUserId":"emp_001","UserSourceBindings":[{"UserSourceId":"dpus_01j8example001","UserSourceName":"零售 ERP 账号体系","CustomerUserId":"emp_001","Revision":3}],"AuthorizedTableCount":5,"Revision":3}]
	Items []*ListDataPermissionCustomerIdentitiesResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The actual number of entries per paging used for this paged query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The opaque token used to query the next page. An empty string indicates the last page.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identifier of the request, used to correlate client requests with server logs.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Includes TotalCount, MappedCount, and UnmappedCount.
	//
	// example:
	//
	// {"TotalCount":120,"MappedCount":98,"UnmappedCount":22}
	Summary *ListDataPermissionCustomerIdentitiesResponseBodySummary `json:"Summary,omitempty" xml:"Summary,omitempty" type:"Struct"`
}

func (s ListDataPermissionCustomerIdentitiesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionCustomerIdentitiesResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) GetItems() []*ListDataPermissionCustomerIdentitiesResponseBodyItems {
	return s.Items
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) GetSummary() *ListDataPermissionCustomerIdentitiesResponseBodySummary {
	return s.Summary
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) SetItems(v []*ListDataPermissionCustomerIdentitiesResponseBodyItems) *ListDataPermissionCustomerIdentitiesResponseBody {
	s.Items = v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) SetMaxResults(v int32) *ListDataPermissionCustomerIdentitiesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) SetNextToken(v string) *ListDataPermissionCustomerIdentitiesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) SetRequestId(v string) *ListDataPermissionCustomerIdentitiesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) SetSummary(v *ListDataPermissionCustomerIdentitiesResponseBodySummary) *ListDataPermissionCustomerIdentitiesResponseBody {
	s.Summary = v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Summary != nil {
		if err := s.Summary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataPermissionCustomerIdentitiesResponseBodyItems struct {
	// The number of controlled tables that the member has been authorized to access in the current database.
	//
	// example:
	//
	// 5
	AuthorizedTableCount *int32 `json:"AuthorizedTableCount,omitempty" xml:"AuthorizedTableCount,omitempty"`
	// The business system user ID bound to the member under the currently selected business identity system. An empty string is returned if it is not bound.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// The list of names of the departments to which the member belongs.
	//
	// example:
	//
	// ["华东销售部","零售运营组"]
	DepartmentNames []*string `json:"DepartmentNames,omitempty" xml:"DepartmentNames,omitempty" type:"Repeated"`
	// The display name of the member.
	//
	// example:
	//
	// Zhang San
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The corporate email associated with the member. An empty string is returned if it is not configured.
	//
	// example:
	//
	// zhangsan@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The corporate employee ID associated with the member. An empty string is returned if it is not configured.
	//
	// example:
	//
	// 084102
	EmployeeId *string `json:"EmployeeId,omitempty" xml:"EmployeeId,omitempty"`
	// The name of the execution account corresponding to the member in the current database. An empty string is returned if it is not configured.
	//
	// example:
	//
	// ada_u_01j8example001
	EngineUser *string `json:"EngineUser,omitempty" xml:"EngineUser,omitempty"`
	// The stable principal_id of the member in ADA.
	//
	// example:
	//
	// ada-1000000000000001
	PrincipalId *string `json:"PrincipalId,omitempty" xml:"PrincipalId,omitempty"`
	// The principal type of the member. Valid values: User and RamRole.
	//
	// example:
	//
	// User
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
	// The revision number of the mapping record of the member under the current business identity system. The value is 0 if it is not bound.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The list of binding details of the member under all business identity systems in the current database.
	//
	// example:
	//
	// [{"UserSourceId":"dpus_01j8example001","UserSourceName":"零售 ERP 账号体系","CustomerUserId":"emp_001","Revision":3}]
	UserSourceBindings []*ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings `json:"UserSourceBindings,omitempty" xml:"UserSourceBindings,omitempty" type:"Repeated"`
	// The ID of the business identity system corresponding to the current query.
	//
	// example:
	//
	// dpus_01j8example001
	UserSourceId *string `json:"UserSourceId,omitempty" xml:"UserSourceId,omitempty"`
}

func (s ListDataPermissionCustomerIdentitiesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionCustomerIdentitiesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetAuthorizedTableCount() *int32 {
	return s.AuthorizedTableCount
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetDepartmentNames() []*string {
	return s.DepartmentNames
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetEmail() *string {
	return s.Email
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetEmployeeId() *string {
	return s.EmployeeId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetEngineUser() *string {
	return s.EngineUser
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetPrincipalId() *string {
	return s.PrincipalId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetRevision() *int64 {
	return s.Revision
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetUserSourceBindings() []*ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings {
	return s.UserSourceBindings
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) GetUserSourceId() *string {
	return s.UserSourceId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetAuthorizedTableCount(v int32) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.AuthorizedTableCount = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetCustomerUserId(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.CustomerUserId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetDepartmentNames(v []*string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.DepartmentNames = v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetDisplayName(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.DisplayName = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetEmail(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.Email = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetEmployeeId(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.EmployeeId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetEngineUser(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.EngineUser = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetPrincipalId(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.PrincipalId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetPrincipalType(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.PrincipalType = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetRevision(v int64) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.Revision = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetUserSourceBindings(v []*ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.UserSourceBindings = v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) SetUserSourceId(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItems {
	s.UserSourceId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItems) Validate() error {
	if s.UserSourceBindings != nil {
		for _, item := range s.UserSourceBindings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings struct {
	// The business system user ID bound to the member under this business identity system.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// The incrementing revision number of this identity mapping record.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The unique identifier of the business identity system.
	//
	// example:
	//
	// dpus_01j8example001
	UserSourceId *string `json:"UserSourceId,omitempty" xml:"UserSourceId,omitempty"`
	// The display name of the business identity system.
	//
	// example:
	//
	// Retail ERP Account System
	UserSourceName *string `json:"UserSourceName,omitempty" xml:"UserSourceName,omitempty"`
}

func (s ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) GoString() string {
	return s.String()
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) GetRevision() *int64 {
	return s.Revision
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) GetUserSourceId() *string {
	return s.UserSourceId
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) GetUserSourceName() *string {
	return s.UserSourceName
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) SetCustomerUserId(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings {
	s.CustomerUserId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) SetRevision(v int64) *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings {
	s.Revision = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) SetUserSourceId(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings {
	s.UserSourceId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) SetUserSourceName(v string) *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings {
	s.UserSourceName = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodyItemsUserSourceBindings) Validate() error {
	return dara.Validate(s)
}

type ListDataPermissionCustomerIdentitiesResponseBodySummary struct {
	// The number of members bound to a business system user ID under the current filter scope.
	//
	// example:
	//
	// 98
	MappedCount *int32 `json:"MappedCount,omitempty" xml:"MappedCount,omitempty"`
	// The total number of members under the current filter scope.
	//
	// example:
	//
	// 120
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The number of members not bound to a business system user ID under the current filter scope.
	//
	// example:
	//
	// 22
	UnmappedCount *int32 `json:"UnmappedCount,omitempty" xml:"UnmappedCount,omitempty"`
}

func (s ListDataPermissionCustomerIdentitiesResponseBodySummary) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionCustomerIdentitiesResponseBodySummary) GoString() string {
	return s.String()
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) GetMappedCount() *int32 {
	return s.MappedCount
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) GetUnmappedCount() *int32 {
	return s.UnmappedCount
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) SetMappedCount(v int32) *ListDataPermissionCustomerIdentitiesResponseBodySummary {
	s.MappedCount = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) SetTotalCount(v int32) *ListDataPermissionCustomerIdentitiesResponseBodySummary {
	s.TotalCount = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) SetUnmappedCount(v int32) *ListDataPermissionCustomerIdentitiesResponseBodySummary {
	s.UnmappedCount = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponseBodySummary) Validate() error {
	return dara.Validate(s)
}

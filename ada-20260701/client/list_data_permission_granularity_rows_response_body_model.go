// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataPermissionGranularityRowsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGranularityId(v string) *ListDataPermissionGranularityRowsResponseBody
	GetGranularityId() *string
	SetManagedTableName(v string) *ListDataPermissionGranularityRowsResponseBody
	GetManagedTableName() *string
	SetMaxResults(v int32) *ListDataPermissionGranularityRowsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListDataPermissionGranularityRowsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListDataPermissionGranularityRowsResponseBody
	GetRequestId() *string
	SetRows(v []*ListDataPermissionGranularityRowsResponseBodyRows) *ListDataPermissionGranularityRowsResponseBody
	GetRows() []*ListDataPermissionGranularityRowsResponseBodyRows
	SetSlots(v []*ListDataPermissionGranularityRowsResponseBodySlots) *ListDataPermissionGranularityRowsResponseBody
	GetSlots() []*ListDataPermissionGranularityRowsResponseBodySlots
	SetTotalCount(v int32) *ListDataPermissionGranularityRowsResponseBody
	GetTotalCount() *int32
}

type ListDataPermissionGranularityRowsResponseBody struct {
	// The unique identifier of the permission granularity corresponding to the current query.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The full name of the managed authorization table in the current database.
	//
	// example:
	//
	// ada_security.perm_dpgran_01j8example001
	ManagedTableName *string `json:"ManagedTableName,omitempty" xml:"ManagedTableName,omitempty"`
	// The actual number of entries per page used in the current paged query.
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
	// The unique identifier of the request, which is used to associate the request with server logs.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Each item includes customer_user_id, matched_principals, dimensions, remark, last_request_id, and updated_at_ms.
	//
	// example:
	//
	// [{"CustomerUserId":"emp_001","MatchedPrincipals":[{"PrincipalType":"User","PrincipalId":"ada-1000000000000001","DisplayName":"张三"}],"Dimensions":{"region_code":"华东","brand_id":1001},"Remark":"华东大区门店授权","LastRequestId":"0A1B2C3D-4E5F-6789-ABCD-EF0123456789","UpdatedAtMs":1788332400000}]
	Rows []*ListDataPermissionGranularityRowsResponseBodyRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
	// The array of permission dimension definitions for the granularity, including key, label, data_type, and allow_wildcard.
	//
	// example:
	//
	// [{"Key":"region_code","Label":"销售大区","DataType":"text","AllowWildcard":true},{"Key":"brand_id","Label":"品牌编号","DataType":"bigint","AllowWildcard":false}]
	Slots []*ListDataPermissionGranularityRowsResponseBodySlots `json:"Slots,omitempty" xml:"Slots,omitempty" type:"Repeated"`
	// The total number of authorization data entries that match the current filter conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDataPermissionGranularityRowsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionGranularityRowsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetGranularityId() *string {
	return s.GranularityId
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetManagedTableName() *string {
	return s.ManagedTableName
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetRows() []*ListDataPermissionGranularityRowsResponseBodyRows {
	return s.Rows
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetSlots() []*ListDataPermissionGranularityRowsResponseBodySlots {
	return s.Slots
}

func (s *ListDataPermissionGranularityRowsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetGranularityId(v string) *ListDataPermissionGranularityRowsResponseBody {
	s.GranularityId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetManagedTableName(v string) *ListDataPermissionGranularityRowsResponseBody {
	s.ManagedTableName = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetMaxResults(v int32) *ListDataPermissionGranularityRowsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetNextToken(v string) *ListDataPermissionGranularityRowsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetRequestId(v string) *ListDataPermissionGranularityRowsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetRows(v []*ListDataPermissionGranularityRowsResponseBodyRows) *ListDataPermissionGranularityRowsResponseBody {
	s.Rows = v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetSlots(v []*ListDataPermissionGranularityRowsResponseBodySlots) *ListDataPermissionGranularityRowsResponseBody {
	s.Slots = v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) SetTotalCount(v int32) *ListDataPermissionGranularityRowsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBody) Validate() error {
	if s.Rows != nil {
		for _, item := range s.Rows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Slots != nil {
		for _, item := range s.Slots {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataPermissionGranularityRowsResponseBodyRows struct {
	// The identifier of the business system user to which the authorization row belongs.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// The dynamic key-value pairs with the dimension code as the key and the dimension authorization value (text or 64-bit integer) as the value.
	//
	// example:
	//
	// {"region_code":"华东","brand_id":1001}
	Dimensions map[string]interface{} `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// The request ID when the authorization row was last written.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	LastRequestId *string `json:"LastRequestId,omitempty" xml:"LastRequestId,omitempty"`
	// The list of summaries of ADA members that have established identity mappings with the business system user ID.
	//
	// example:
	//
	// [{"PrincipalType":"User","PrincipalId":"ada-1000000000000001","DisplayName":"张三"}]
	MatchedPrincipals []*ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals `json:"MatchedPrincipals,omitempty" xml:"MatchedPrincipals,omitempty" type:"Repeated"`
	// The descriptive text used for display and search positioning, which is not involved in row-level filtering of the data table.
	//
	// example:
	//
	// Store authorization for the East China region
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The last update time of the authorization row, in the UNIX millisecond timestamp format.
	//
	// example:
	//
	// 1788332400000
	UpdatedAtMs *int64 `json:"UpdatedAtMs,omitempty" xml:"UpdatedAtMs,omitempty"`
}

func (s ListDataPermissionGranularityRowsResponseBodyRows) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionGranularityRowsResponseBodyRows) GoString() string {
	return s.String()
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) GetDimensions() map[string]interface{} {
	return s.Dimensions
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) GetLastRequestId() *string {
	return s.LastRequestId
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) GetMatchedPrincipals() []*ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals {
	return s.MatchedPrincipals
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) GetRemark() *string {
	return s.Remark
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) GetUpdatedAtMs() *int64 {
	return s.UpdatedAtMs
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) SetCustomerUserId(v string) *ListDataPermissionGranularityRowsResponseBodyRows {
	s.CustomerUserId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) SetDimensions(v map[string]interface{}) *ListDataPermissionGranularityRowsResponseBodyRows {
	s.Dimensions = v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) SetLastRequestId(v string) *ListDataPermissionGranularityRowsResponseBodyRows {
	s.LastRequestId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) SetMatchedPrincipals(v []*ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) *ListDataPermissionGranularityRowsResponseBodyRows {
	s.MatchedPrincipals = v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) SetRemark(v string) *ListDataPermissionGranularityRowsResponseBodyRows {
	s.Remark = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) SetUpdatedAtMs(v int64) *ListDataPermissionGranularityRowsResponseBodyRows {
	s.UpdatedAtMs = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRows) Validate() error {
	if s.MatchedPrincipals != nil {
		for _, item := range s.MatchedPrincipals {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals struct {
	// The display name of the member.
	//
	// example:
	//
	// Zhang San
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The stable principal_id of the member in ADA.
	//
	// example:
	//
	// ada-1000000000000001
	PrincipalId *string `json:"PrincipalId,omitempty" xml:"PrincipalId,omitempty"`
	// The principal type of the member. Valid values: User, RamRole.
	//
	// example:
	//
	// User
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) GoString() string {
	return s.String()
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) GetPrincipalId() *string {
	return s.PrincipalId
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) SetDisplayName(v string) *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals {
	s.DisplayName = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) SetPrincipalId(v string) *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals {
	s.PrincipalId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) SetPrincipalType(v string) *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals {
	s.PrincipalType = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodyRowsMatchedPrincipals) Validate() error {
	return dara.Validate(s)
}

type ListDataPermissionGranularityRowsResponseBodySlots struct {
	// Specifies whether to allow the use of 	- to wildcard all values. This can be enabled only for dimensions of the text type.
	//
	// example:
	//
	// true
	AllowWildcard *bool `json:"AllowWildcard,omitempty" xml:"AllowWildcard,omitempty"`
	// The data type of the dimension column. Valid values: text, bigint.
	//
	// example:
	//
	// text
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The name of the dimension column in the managed authorization table.
	//
	// example:
	//
	// region_code
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The Chinese name of the dimension for display purposes.
	//
	// example:
	//
	// 销售大区
	Label *string `json:"Label,omitempty" xml:"Label,omitempty"`
}

func (s ListDataPermissionGranularityRowsResponseBodySlots) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionGranularityRowsResponseBodySlots) GoString() string {
	return s.String()
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) GetAllowWildcard() *bool {
	return s.AllowWildcard
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) GetDataType() *string {
	return s.DataType
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) GetKey() *string {
	return s.Key
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) GetLabel() *string {
	return s.Label
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) SetAllowWildcard(v bool) *ListDataPermissionGranularityRowsResponseBodySlots {
	s.AllowWildcard = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) SetDataType(v string) *ListDataPermissionGranularityRowsResponseBodySlots {
	s.DataType = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) SetKey(v string) *ListDataPermissionGranularityRowsResponseBodySlots {
	s.Key = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) SetLabel(v string) *ListDataPermissionGranularityRowsResponseBodySlots {
	s.Label = &v
	return s
}

func (s *ListDataPermissionGranularityRowsResponseBodySlots) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCategoryMountedTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListCategoryMountedTablesResponseBodyData) *ListCategoryMountedTablesResponseBody
	GetData() []*ListCategoryMountedTablesResponseBodyData
	SetErrorCode(v string) *ListCategoryMountedTablesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListCategoryMountedTablesResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *ListCategoryMountedTablesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCategoryMountedTablesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListCategoryMountedTablesResponseBody
	GetTotalCount() *int64
}

type ListCategoryMountedTablesResponseBody struct {
	// The list of mounted tables under the directory, including the current mount path.
	Data []*ListCategoryMountedTablesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of tables that meet the query conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCategoryMountedTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCategoryMountedTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListCategoryMountedTablesResponseBody) GetData() []*ListCategoryMountedTablesResponseBodyData {
	return s.Data
}

func (s *ListCategoryMountedTablesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCategoryMountedTablesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListCategoryMountedTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCategoryMountedTablesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCategoryMountedTablesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListCategoryMountedTablesResponseBody) SetData(v []*ListCategoryMountedTablesResponseBodyData) *ListCategoryMountedTablesResponseBody {
	s.Data = v
	return s
}

func (s *ListCategoryMountedTablesResponseBody) SetErrorCode(v string) *ListCategoryMountedTablesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBody) SetErrorMessage(v string) *ListCategoryMountedTablesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBody) SetRequestId(v string) *ListCategoryMountedTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBody) SetSuccess(v bool) *ListCategoryMountedTablesResponseBody {
	s.Success = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBody) SetTotalCount(v int64) *ListCategoryMountedTablesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCategoryMountedTablesResponseBodyData struct {
	// The depth of the current mount directory.
	//
	// example:
	//
	// 1
	CategoryDepth *int32 `json:"CategoryDepth,omitempty" xml:"CategoryDepth,omitempty"`
	// The ID of the current mount directory.
	//
	// example:
	//
	// FC-0F46B2A2E4FA22AF
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The name of the current mount directory.
	//
	// example:
	//
	// Sample category
	CategoryName *string `json:"CategoryName,omitempty" xml:"CategoryName,omitempty"`
	// The full path from the root of the directory tree to the current mount directory, such as CTO Line/Supply Chain/Inventory Management.
	//
	// example:
	//
	// CTO/Data
	CategoryPath *string `json:"CategoryPath,omitempty" xml:"CategoryPath,omitempty"`
	// The database ID.
	//
	// example:
	//
	// 29697XXX
	DbId *int32 `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The database name.
	//
	// example:
	//
	// fruit_shop
	DbName *string `json:"DbName,omitempty" xml:"DbName,omitempty"`
	// The table description.
	//
	// example:
	//
	// Test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// 291XXX
	InstanceId *int32 `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance alias.
	//
	// example:
	//
	// ros-fvt-pre-821ce
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The schema name.
	//
	// example:
	//
	// as_task_engine
	SchemaName *string `json:"SchemaName,omitempty" xml:"SchemaName,omitempty"`
	// The table ID.
	//
	// example:
	//
	// 1760934XXX
	TableId *int64 `json:"TableId,omitempty" xml:"TableId,omitempty"`
	// The table name.
	//
	// example:
	//
	// tab_add_teacher_record
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s ListCategoryMountedTablesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCategoryMountedTablesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCategoryMountedTablesResponseBodyData) GetCategoryDepth() *int32 {
	return s.CategoryDepth
}

func (s *ListCategoryMountedTablesResponseBodyData) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *ListCategoryMountedTablesResponseBodyData) GetCategoryName() *string {
	return s.CategoryName
}

func (s *ListCategoryMountedTablesResponseBodyData) GetCategoryPath() *string {
	return s.CategoryPath
}

func (s *ListCategoryMountedTablesResponseBodyData) GetDbId() *int32 {
	return s.DbId
}

func (s *ListCategoryMountedTablesResponseBodyData) GetDbName() *string {
	return s.DbName
}

func (s *ListCategoryMountedTablesResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *ListCategoryMountedTablesResponseBodyData) GetInstanceId() *int32 {
	return s.InstanceId
}

func (s *ListCategoryMountedTablesResponseBodyData) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListCategoryMountedTablesResponseBodyData) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListCategoryMountedTablesResponseBodyData) GetTableId() *int64 {
	return s.TableId
}

func (s *ListCategoryMountedTablesResponseBodyData) GetTableName() *string {
	return s.TableName
}

func (s *ListCategoryMountedTablesResponseBodyData) SetCategoryDepth(v int32) *ListCategoryMountedTablesResponseBodyData {
	s.CategoryDepth = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetCategoryId(v int64) *ListCategoryMountedTablesResponseBodyData {
	s.CategoryId = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetCategoryName(v string) *ListCategoryMountedTablesResponseBodyData {
	s.CategoryName = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetCategoryPath(v string) *ListCategoryMountedTablesResponseBodyData {
	s.CategoryPath = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetDbId(v int32) *ListCategoryMountedTablesResponseBodyData {
	s.DbId = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetDbName(v string) *ListCategoryMountedTablesResponseBodyData {
	s.DbName = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetDescription(v string) *ListCategoryMountedTablesResponseBodyData {
	s.Description = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetInstanceId(v int32) *ListCategoryMountedTablesResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetInstanceName(v string) *ListCategoryMountedTablesResponseBodyData {
	s.InstanceName = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetSchemaName(v string) *ListCategoryMountedTablesResponseBodyData {
	s.SchemaName = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetTableId(v int64) *ListCategoryMountedTablesResponseBodyData {
	s.TableId = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) SetTableName(v string) *ListCategoryMountedTablesResponseBodyData {
	s.TableName = &v
	return s
}

func (s *ListCategoryMountedTablesResponseBodyData) Validate() error {
	return dara.Validate(s)
}

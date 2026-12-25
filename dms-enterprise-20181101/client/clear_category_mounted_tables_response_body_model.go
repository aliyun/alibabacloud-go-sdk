// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearCategoryMountedTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ClearCategoryMountedTablesResponseBodyData) *ClearCategoryMountedTablesResponseBody
	GetData() *ClearCategoryMountedTablesResponseBodyData
	SetErrorCode(v string) *ClearCategoryMountedTablesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ClearCategoryMountedTablesResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *ClearCategoryMountedTablesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ClearCategoryMountedTablesResponseBody
	GetSuccess() *bool
}

type ClearCategoryMountedTablesResponseBody struct {
	// The clearing results.
	//
	// This parameter is required.
	Data *ClearCategoryMountedTablesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
}

func (s ClearCategoryMountedTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ClearCategoryMountedTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ClearCategoryMountedTablesResponseBody) GetData() *ClearCategoryMountedTablesResponseBodyData {
	return s.Data
}

func (s *ClearCategoryMountedTablesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ClearCategoryMountedTablesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ClearCategoryMountedTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ClearCategoryMountedTablesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ClearCategoryMountedTablesResponseBody) SetData(v *ClearCategoryMountedTablesResponseBodyData) *ClearCategoryMountedTablesResponseBody {
	s.Data = v
	return s
}

func (s *ClearCategoryMountedTablesResponseBody) SetErrorCode(v string) *ClearCategoryMountedTablesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBody) SetErrorMessage(v string) *ClearCategoryMountedTablesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBody) SetRequestId(v string) *ClearCategoryMountedTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBody) SetSuccess(v bool) *ClearCategoryMountedTablesResponseBody {
	s.Success = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ClearCategoryMountedTablesResponseBodyData struct {
	// The ID of the cleared category.
	//
	// example:
	//
	// FC-0F46B2A2E4FA22AF
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The name of the cleared category.
	//
	// example:
	//
	// Sample category
	CategoryName *string `json:"CategoryName,omitempty" xml:"CategoryName,omitempty"`
	// The number of mount relationships cleared. If DryRun is set to true, this value indicates the number of mount relationships that will be cleared.
	//
	// example:
	//
	// 1
	ClearedRelationCount *int32 `json:"ClearedRelationCount,omitempty" xml:"ClearedRelationCount,omitempty"`
	// The number of affected tables after deduplication.
	//
	// example:
	//
	// 1
	ClearedTableCount *int32 `json:"ClearedTableCount,omitempty" xml:"ClearedTableCount,omitempty"`
	// The sample IDs of the affected tables. A maximum of 200 IDs are returned.
	ClearedTableIds []*int64 `json:"ClearedTableIds,omitempty" xml:"ClearedTableIds,omitempty" type:"Repeated"`
	// Indicates whether the dry run mode is enabled.
	//
	// example:
	//
	// True
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The number of categories scanned in this operation, including the specified category and all its descendant categories.
	//
	// example:
	//
	// 1
	ScannedCategoryCount *int32 `json:"ScannedCategoryCount,omitempty" xml:"ScannedCategoryCount,omitempty"`
}

func (s ClearCategoryMountedTablesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ClearCategoryMountedTablesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetCategoryName() *string {
	return s.CategoryName
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetClearedRelationCount() *int32 {
	return s.ClearedRelationCount
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetClearedTableCount() *int32 {
	return s.ClearedTableCount
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetClearedTableIds() []*int64 {
	return s.ClearedTableIds
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetDryRun() *bool {
	return s.DryRun
}

func (s *ClearCategoryMountedTablesResponseBodyData) GetScannedCategoryCount() *int32 {
	return s.ScannedCategoryCount
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetCategoryId(v int64) *ClearCategoryMountedTablesResponseBodyData {
	s.CategoryId = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetCategoryName(v string) *ClearCategoryMountedTablesResponseBodyData {
	s.CategoryName = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetClearedRelationCount(v int32) *ClearCategoryMountedTablesResponseBodyData {
	s.ClearedRelationCount = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetClearedTableCount(v int32) *ClearCategoryMountedTablesResponseBodyData {
	s.ClearedTableCount = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetClearedTableIds(v []*int64) *ClearCategoryMountedTablesResponseBodyData {
	s.ClearedTableIds = v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetDryRun(v bool) *ClearCategoryMountedTablesResponseBodyData {
	s.DryRun = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) SetScannedCategoryCount(v int32) *ClearCategoryMountedTablesResponseBodyData {
	s.ScannedCategoryCount = &v
	return s
}

func (s *ClearCategoryMountedTablesResponseBodyData) Validate() error {
	return dara.Validate(s)
}

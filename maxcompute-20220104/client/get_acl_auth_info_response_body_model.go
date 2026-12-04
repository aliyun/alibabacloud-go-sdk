// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAclAuthInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAclAuthInfoResponseBodyData) *GetAclAuthInfoResponseBody
	GetData() *GetAclAuthInfoResponseBodyData
	SetRequestId(v string) *GetAclAuthInfoResponseBody
	GetRequestId() *string
}

type GetAclAuthInfoResponseBody struct {
	// The object permission check results and the total number of results.
	Data *GetAclAuthInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID, which can be used to locate server-side call logs.
	//
	// example:
	//
	// EFAB5AA9-394A-5B28-81FB-A32F03C4DD13
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAclAuthInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAclAuthInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetAclAuthInfoResponseBody) GetData() *GetAclAuthInfoResponseBodyData {
	return s.Data
}

func (s *GetAclAuthInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAclAuthInfoResponseBody) SetData(v *GetAclAuthInfoResponseBodyData) *GetAclAuthInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetAclAuthInfoResponseBody) SetRequestId(v string) *GetAclAuthInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAclAuthInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAclAuthInfoResponseBodyData struct {
	// The page number of the results, which is fixed to 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of objects returned for this permission check.
	//
	// example:
	//
	// 1
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The list of permission check results for the specified objects.
	Result []*GetAclAuthInfoResponseBodyDataResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	// The total number of results returned for this permission check.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s GetAclAuthInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAclAuthInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAclAuthInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetAclAuthInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetAclAuthInfoResponseBodyData) GetResult() []*GetAclAuthInfoResponseBodyDataResult {
	return s.Result
}

func (s *GetAclAuthInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetAclAuthInfoResponseBodyData) SetPageNumber(v int64) *GetAclAuthInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyData) SetPageSize(v int64) *GetAclAuthInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyData) SetResult(v []*GetAclAuthInfoResponseBodyDataResult) *GetAclAuthInfoResponseBodyData {
	s.Result = v
	return s
}

func (s *GetAclAuthInfoResponseBodyData) SetTotalCount(v int64) *GetAclAuthInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyData) Validate() error {
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAclAuthInfoResponseBodyDataResult struct {
	// The operation to be checked. Valid values: SELECT and DESCRIBE.
	//
	// example:
	//
	// SELECT
	ActionType *string `json:"actionType,omitempty" xml:"actionType,omitempty"`
	// Indicates whether the caller has the permissions for the specified operation. A value of true indicates that the caller is authorized. A value of false indicates that the caller is not authorized.
	//
	// example:
	//
	// true
	IsGranted *bool `json:"isGranted,omitempty" xml:"isGranted,omitempty"`
	// The name of the checked object.
	//
	// example:
	//
	// sales_daily
	ObjectName *string `json:"objectName,omitempty" xml:"objectName,omitempty"`
	// The object type to be checked. Valid values: TABLE, FUNCTION, and RESOURCE.
	//
	// example:
	//
	// TABLE
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
}

func (s GetAclAuthInfoResponseBodyDataResult) String() string {
	return dara.Prettify(s)
}

func (s GetAclAuthInfoResponseBodyDataResult) GoString() string {
	return s.String()
}

func (s *GetAclAuthInfoResponseBodyDataResult) GetActionType() *string {
	return s.ActionType
}

func (s *GetAclAuthInfoResponseBodyDataResult) GetIsGranted() *bool {
	return s.IsGranted
}

func (s *GetAclAuthInfoResponseBodyDataResult) GetObjectName() *string {
	return s.ObjectName
}

func (s *GetAclAuthInfoResponseBodyDataResult) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetAclAuthInfoResponseBodyDataResult) SetActionType(v string) *GetAclAuthInfoResponseBodyDataResult {
	s.ActionType = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyDataResult) SetIsGranted(v bool) *GetAclAuthInfoResponseBodyDataResult {
	s.IsGranted = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyDataResult) SetObjectName(v string) *GetAclAuthInfoResponseBodyDataResult {
	s.ObjectName = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyDataResult) SetObjectType(v string) *GetAclAuthInfoResponseBodyDataResult {
	s.ObjectType = &v
	return s
}

func (s *GetAclAuthInfoResponseBodyDataResult) Validate() error {
	return dara.Validate(s)
}

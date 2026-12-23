// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableBusinessActionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBlocked(v bool) *ListAvailableBusinessActionsResponseBody
	GetBlocked() *bool
	SetCode(v string) *ListAvailableBusinessActionsResponseBody
	GetCode() *string
	SetDiagnostics(v []*ListAvailableBusinessActionsResponseBodyDiagnostics) *ListAvailableBusinessActionsResponseBody
	GetDiagnostics() []*ListAvailableBusinessActionsResponseBodyDiagnostics
	SetItems(v []*ListAvailableBusinessActionsResponseBodyItems) *ListAvailableBusinessActionsResponseBody
	GetItems() []*ListAvailableBusinessActionsResponseBodyItems
	SetMessage(v string) *ListAvailableBusinessActionsResponseBody
	GetMessage() *string
	SetPage(v int64) *ListAvailableBusinessActionsResponseBody
	GetPage() *int64
	SetPageSize(v int64) *ListAvailableBusinessActionsResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *ListAvailableBusinessActionsResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListAvailableBusinessActionsResponseBody
	GetTotal() *int64
}

type ListAvailableBusinessActionsResponseBody struct {
	// Indicates whether the directory query is blocked. For related causes, see diagnostics.
	//
	// example:
	//
	// false
	Blocked *bool `json:"blocked,omitempty" xml:"blocked,omitempty"`
	// The response status code of the request.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of diagnostic information for the directory query.
	Diagnostics []*ListAvailableBusinessActionsResponseBodyDiagnostics `json:"diagnostics,omitempty" xml:"diagnostics,omitempty" type:"Repeated"`
	// The list of available business actions on the current page.
	Items []*ListAvailableBusinessActionsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The response message of the request.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The page number of the returned results.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of items per page for the returned results.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The unique identifier of the request, which is used to locate the request.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of business actions that meet the query conditions.
	//
	// example:
	//
	// 1
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListAvailableBusinessActionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsResponseBody) GetBlocked() *bool {
	return s.Blocked
}

func (s *ListAvailableBusinessActionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAvailableBusinessActionsResponseBody) GetDiagnostics() []*ListAvailableBusinessActionsResponseBodyDiagnostics {
	return s.Diagnostics
}

func (s *ListAvailableBusinessActionsResponseBody) GetItems() []*ListAvailableBusinessActionsResponseBodyItems {
	return s.Items
}

func (s *ListAvailableBusinessActionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAvailableBusinessActionsResponseBody) GetPage() *int64 {
	return s.Page
}

func (s *ListAvailableBusinessActionsResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAvailableBusinessActionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAvailableBusinessActionsResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListAvailableBusinessActionsResponseBody) SetBlocked(v bool) *ListAvailableBusinessActionsResponseBody {
	s.Blocked = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetCode(v string) *ListAvailableBusinessActionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetDiagnostics(v []*ListAvailableBusinessActionsResponseBodyDiagnostics) *ListAvailableBusinessActionsResponseBody {
	s.Diagnostics = v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetItems(v []*ListAvailableBusinessActionsResponseBodyItems) *ListAvailableBusinessActionsResponseBody {
	s.Items = v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetMessage(v string) *ListAvailableBusinessActionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetPage(v int64) *ListAvailableBusinessActionsResponseBody {
	s.Page = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetPageSize(v int64) *ListAvailableBusinessActionsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetRequestId(v string) *ListAvailableBusinessActionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) SetTotal(v int64) *ListAvailableBusinessActionsResponseBody {
	s.Total = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBody) Validate() error {
	if s.Diagnostics != nil {
		for _, item := range s.Diagnostics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAvailableBusinessActionsResponseBodyDiagnostics struct {
	// The handling hint corresponding to the diagnostic reason.
	//
	// example:
	//
	// The business action directory is temporarily unavailable. Try again later
	Hint *string `json:"hint,omitempty" xml:"hint,omitempty"`
	// The diagnostic reason code.
	//
	// example:
	//
	// SOURCE_READ_FAILED
	ReasonCode *string `json:"reasonCode,omitempty" xml:"reasonCode,omitempty"`
}

func (s ListAvailableBusinessActionsResponseBodyDiagnostics) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsResponseBodyDiagnostics) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsResponseBodyDiagnostics) GetHint() *string {
	return s.Hint
}

func (s *ListAvailableBusinessActionsResponseBodyDiagnostics) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *ListAvailableBusinessActionsResponseBodyDiagnostics) SetHint(v string) *ListAvailableBusinessActionsResponseBodyDiagnostics {
	s.Hint = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyDiagnostics) SetReasonCode(v string) *ListAvailableBusinessActionsResponseBodyDiagnostics {
	s.ReasonCode = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyDiagnostics) Validate() error {
	return dara.Validate(s)
}

type ListAvailableBusinessActionsResponseBodyItems struct {
	// The business action ID. After the action is selected, it is sent along with the published version and name in the chat message.
	//
	// example:
	//
	// 208
	ActionId *string `json:"actionId,omitempty" xml:"actionId,omitempty"`
	// The feature description of the business action.
	//
	// example:
	//
	// Modify the follow-up status of a specified customer
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Indicates whether the business action matches the specified digital employees. Matched items are displayed first.
	//
	// example:
	//
	// true
	Matched *bool `json:"matched,omitempty" xml:"matched,omitempty"`
	// The name of the business action. After the action is selected, it is sent along with the action ID and published version in the chat message.
	//
	// example:
	//
	// Update customer follow-up status
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The list of operation types included in the business action.
	//
	// example:
	//
	// ["data_modify", "mcp"]
	OperationKinds []*string `json:"operationKinds,omitempty" xml:"operationKinds,omitempty" type:"Repeated"`
	// The published version of the business action. After the action is selected, it is sent along with the action ID and name in the chat message.
	//
	// example:
	//
	// 3
	PublishedVersion *int64 `json:"publishedVersion,omitempty" xml:"publishedVersion,omitempty"`
	// The matching rank value of the business action.
	//
	// example:
	//
	// 0
	Rank *int64 `json:"rank,omitempty" xml:"rank,omitempty"`
	// The list of target object type references for the business action.
	TargetRefs []*ListAvailableBusinessActionsResponseBodyItemsTargetRefs `json:"targetRefs,omitempty" xml:"targetRefs,omitempty" type:"Repeated"`
}

func (s ListAvailableBusinessActionsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetActionId() *string {
	return s.ActionId
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetMatched() *bool {
	return s.Matched
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetOperationKinds() []*string {
	return s.OperationKinds
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetPublishedVersion() *int64 {
	return s.PublishedVersion
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetRank() *int64 {
	return s.Rank
}

func (s *ListAvailableBusinessActionsResponseBodyItems) GetTargetRefs() []*ListAvailableBusinessActionsResponseBodyItemsTargetRefs {
	return s.TargetRefs
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetActionId(v string) *ListAvailableBusinessActionsResponseBodyItems {
	s.ActionId = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetDescription(v string) *ListAvailableBusinessActionsResponseBodyItems {
	s.Description = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetMatched(v bool) *ListAvailableBusinessActionsResponseBodyItems {
	s.Matched = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetName(v string) *ListAvailableBusinessActionsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetOperationKinds(v []*string) *ListAvailableBusinessActionsResponseBodyItems {
	s.OperationKinds = v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetPublishedVersion(v int64) *ListAvailableBusinessActionsResponseBodyItems {
	s.PublishedVersion = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetRank(v int64) *ListAvailableBusinessActionsResponseBodyItems {
	s.Rank = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) SetTargetRefs(v []*ListAvailableBusinessActionsResponseBodyItemsTargetRefs) *ListAvailableBusinessActionsResponseBodyItems {
	s.TargetRefs = v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItems) Validate() error {
	if s.TargetRefs != nil {
		for _, item := range s.TargetRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAvailableBusinessActionsResponseBodyItemsTargetRefs struct {
	// The name of the object graph to which the target object type belongs.
	//
	// example:
	//
	// sales
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The name of the target object type.
	//
	// example:
	//
	// customer
	ObjectTypeName *string `json:"objectTypeName,omitempty" xml:"objectTypeName,omitempty"`
}

func (s ListAvailableBusinessActionsResponseBodyItemsTargetRefs) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsResponseBodyItemsTargetRefs) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsResponseBodyItemsTargetRefs) GetGraphName() *string {
	return s.GraphName
}

func (s *ListAvailableBusinessActionsResponseBodyItemsTargetRefs) GetObjectTypeName() *string {
	return s.ObjectTypeName
}

func (s *ListAvailableBusinessActionsResponseBodyItemsTargetRefs) SetGraphName(v string) *ListAvailableBusinessActionsResponseBodyItemsTargetRefs {
	s.GraphName = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItemsTargetRefs) SetObjectTypeName(v string) *ListAvailableBusinessActionsResponseBodyItemsTargetRefs {
	s.ObjectTypeName = &v
	return s
}

func (s *ListAvailableBusinessActionsResponseBodyItemsTargetRefs) Validate() error {
	return dara.Validate(s)
}

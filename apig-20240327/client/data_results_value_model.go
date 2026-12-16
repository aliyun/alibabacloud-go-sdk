// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataResultsValue interface {
	dara.Model
	String() string
	GoString() string
	SetRouteId(v string) *DataResultsValue
	GetRouteId() *string
	SetStatus(v string) *DataResultsValue
	GetStatus() *string
	SetErrorMessage(v string) *DataResultsValue
	GetErrorMessage() *string
	SetSkipReason(v string) *DataResultsValue
	GetSkipReason() *string
}

type DataResultsValue struct {
	// The route ID corresponding to this result, which is consistent with the key in results.
	//
	// example:
	//
	// hr-cr82undlhtgr01****
	RouteId *string `json:"routeId,omitempty" xml:"routeId,omitempty"`
	// The final deletion result of the route. A value of Succeeded indicates that the route is successfully deleted. A value of Failed indicates that the route fails to be deleted.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The cause of the deletion failure for the route. This field is returned only when status is Failed.
	//
	// example:
	//
	// ErrorType: Conflict, ErrorCode: DeleteRouteRequireUndeployed, Message: the route orders is in status Deployed, please undeploy it before deleting., Params: [orders Deployed]
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The reason why the route is skipped. This parameter is returned only when status is Skipped.
	//
	// example:
	//
	// route is NotDeployed based on the deploy status read in this batch, no undeploy action is required
	SkipReason *string `json:"skipReason,omitempty" xml:"skipReason,omitempty"`
}

func (s DataResultsValue) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValue) GoString() string {
	return s.String()
}

func (s *DataResultsValue) GetRouteId() *string {
	return s.RouteId
}

func (s *DataResultsValue) GetStatus() *string {
	return s.Status
}

func (s *DataResultsValue) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DataResultsValue) GetSkipReason() *string {
	return s.SkipReason
}

func (s *DataResultsValue) SetRouteId(v string) *DataResultsValue {
	s.RouteId = &v
	return s
}

func (s *DataResultsValue) SetStatus(v string) *DataResultsValue {
	s.Status = &v
	return s
}

func (s *DataResultsValue) SetErrorMessage(v string) *DataResultsValue {
	s.ErrorMessage = &v
	return s
}

func (s *DataResultsValue) SetSkipReason(v string) *DataResultsValue {
	s.SkipReason = &v
	return s
}

func (s *DataResultsValue) Validate() error {
	return dara.Validate(s)
}

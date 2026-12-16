// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUndeployHttpApiRoutesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchUndeployHttpApiRoutesResponseBody
	GetCode() *string
	SetData(v *BatchUndeployHttpApiRoutesResponseBodyData) *BatchUndeployHttpApiRoutesResponseBody
	GetData() *BatchUndeployHttpApiRoutesResponseBodyData
	SetMessage(v string) *BatchUndeployHttpApiRoutesResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchUndeployHttpApiRoutesResponseBody
	GetRequestId() *string
}

type BatchUndeployHttpApiRoutesResponseBody struct {
	// The request status code. A value of Ok indicates that the request is successful. For the processing result of each route, see data.results.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The undeployment results and quantity statistics for the current batch of routes.
	//
	// example:
	//
	// {"results":{"hr-cr82undlhtgr01****":{"routeId":"hr-cr82undlhtgr01****","status":"Pending"},"hr-cr82undlhtgr02****":{"routeId":"hr-cr82undlhtgr02****","status":"Skipped","skipReason":"route is NotDeployed based on the deploy status read in this batch, no undeploy action is required"}},"skippedCount":1}
	Data *BatchUndeployHttpApiRoutesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error message returned when the request fails. For the cause of failure of a single route, see the errorMessage of the corresponding result.
	//
	// example:
	//
	// the route one or more requested routes is not found.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to troubleshoot call issues.
	//
	// example:
	//
	// 3A164B87-7D8E-4C42-A818-110000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s BatchUndeployHttpApiRoutesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchUndeployHttpApiRoutesResponseBody) GoString() string {
	return s.String()
}

func (s *BatchUndeployHttpApiRoutesResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchUndeployHttpApiRoutesResponseBody) GetData() *BatchUndeployHttpApiRoutesResponseBodyData {
	return s.Data
}

func (s *BatchUndeployHttpApiRoutesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchUndeployHttpApiRoutesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchUndeployHttpApiRoutesResponseBody) SetCode(v string) *BatchUndeployHttpApiRoutesResponseBody {
	s.Code = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBody) SetData(v *BatchUndeployHttpApiRoutesResponseBodyData) *BatchUndeployHttpApiRoutesResponseBody {
	s.Data = v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBody) SetMessage(v string) *BatchUndeployHttpApiRoutesResponseBody {
	s.Message = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBody) SetRequestId(v string) *BatchUndeployHttpApiRoutesResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchUndeployHttpApiRoutesResponseBodyData struct {
	// The number of routes that fail to be undeployed. This parameter is returned only in synchronous mode and is omitted in asynchronous mode.
	//
	// example:
	//
	// 0
	FailedCount *int32 `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	// The undeployment results returned by route ID. Each key corresponds to a target route.
	//
	// example:
	//
	// {"hr-cr82undlhtgr01****":{"routeId":"hr-cr82undlhtgr01****","status":"Pending"},"hr-cr82undlhtgr02****":{"routeId":"hr-cr82undlhtgr02****","status":"Skipped","skipReason":"route is NotDeployed based on the deploy status read in this batch, no undeploy action is required"}}
	Results map[string]*DataResultsValue `json:"results,omitempty" xml:"results,omitempty"`
	// The number of routes whose status is Skipped. This parameter is returned in both synchronous and asynchronous modes. Skipped routes are counted separately.
	//
	// example:
	//
	// 1
	SkippedCount *int32 `json:"skippedCount,omitempty" xml:"skippedCount,omitempty"`
	// The number of routes that are successfully undeployed. This parameter is returned only in synchronous mode and is omitted in asynchronous mode.
	//
	// example:
	//
	// 1
	SuccessCount *int32 `json:"successCount,omitempty" xml:"successCount,omitempty"`
}

func (s BatchUndeployHttpApiRoutesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BatchUndeployHttpApiRoutesResponseBodyData) GoString() string {
	return s.String()
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) GetResults() map[string]*DataResultsValue {
	return s.Results
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) GetSkippedCount() *int32 {
	return s.SkippedCount
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) SetFailedCount(v int32) *BatchUndeployHttpApiRoutesResponseBodyData {
	s.FailedCount = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) SetResults(v map[string]*DataResultsValue) *BatchUndeployHttpApiRoutesResponseBodyData {
	s.Results = v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) SetSkippedCount(v int32) *BatchUndeployHttpApiRoutesResponseBodyData {
	s.SkippedCount = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) SetSuccessCount(v int32) *BatchUndeployHttpApiRoutesResponseBodyData {
	s.SuccessCount = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesResponseBodyData) Validate() error {
	return dara.Validate(s)
}

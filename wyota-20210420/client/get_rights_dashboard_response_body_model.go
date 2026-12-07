// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRightsDashboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetRightsDashboardResponseBody
	GetCode() *string
	SetData(v *GetRightsDashboardResponseBodyData) *GetRightsDashboardResponseBody
	GetData() *GetRightsDashboardResponseBodyData
	SetHttpStatusCode(v int32) *GetRightsDashboardResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetRightsDashboardResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetRightsDashboardResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetRightsDashboardResponseBody
	GetSuccess() *bool
}

type GetRightsDashboardResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The privilege information.
	Data *GetRightsDashboardResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID used to locate the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. true indicates success, and false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetRightsDashboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRightsDashboardResponseBody) GoString() string {
	return s.String()
}

func (s *GetRightsDashboardResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetRightsDashboardResponseBody) GetData() *GetRightsDashboardResponseBodyData {
	return s.Data
}

func (s *GetRightsDashboardResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetRightsDashboardResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetRightsDashboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRightsDashboardResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetRightsDashboardResponseBody) SetCode(v string) *GetRightsDashboardResponseBody {
	s.Code = &v
	return s
}

func (s *GetRightsDashboardResponseBody) SetData(v *GetRightsDashboardResponseBodyData) *GetRightsDashboardResponseBody {
	s.Data = v
	return s
}

func (s *GetRightsDashboardResponseBody) SetHttpStatusCode(v int32) *GetRightsDashboardResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetRightsDashboardResponseBody) SetMessage(v string) *GetRightsDashboardResponseBody {
	s.Message = &v
	return s
}

func (s *GetRightsDashboardResponseBody) SetRequestId(v string) *GetRightsDashboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRightsDashboardResponseBody) SetSuccess(v bool) *GetRightsDashboardResponseBody {
	s.Success = &v
	return s
}

func (s *GetRightsDashboardResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetRightsDashboardResponseBodyData struct {
	// The number of privileges that failed to activate.
	//
	// example:
	//
	// 1
	ActivateFailedCount *int32 `json:"ActivateFailedCount,omitempty" xml:"ActivateFailedCount,omitempty"`
	// The number of privileges nearing expiration.
	//
	// example:
	//
	// 2
	NearExpireCount *int32 `json:"NearExpireCount,omitempty" xml:"NearExpireCount,omitempty"`
	// The number of privileges pending activation.
	//
	// example:
	//
	// 5
	WaitActivateCount *int32 `json:"WaitActivateCount,omitempty" xml:"WaitActivateCount,omitempty"`
}

func (s GetRightsDashboardResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetRightsDashboardResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetRightsDashboardResponseBodyData) GetActivateFailedCount() *int32 {
	return s.ActivateFailedCount
}

func (s *GetRightsDashboardResponseBodyData) GetNearExpireCount() *int32 {
	return s.NearExpireCount
}

func (s *GetRightsDashboardResponseBodyData) GetWaitActivateCount() *int32 {
	return s.WaitActivateCount
}

func (s *GetRightsDashboardResponseBodyData) SetActivateFailedCount(v int32) *GetRightsDashboardResponseBodyData {
	s.ActivateFailedCount = &v
	return s
}

func (s *GetRightsDashboardResponseBodyData) SetNearExpireCount(v int32) *GetRightsDashboardResponseBodyData {
	s.NearExpireCount = &v
	return s
}

func (s *GetRightsDashboardResponseBodyData) SetWaitActivateCount(v int32) *GetRightsDashboardResponseBodyData {
	s.WaitActivateCount = &v
	return s
}

func (s *GetRightsDashboardResponseBodyData) Validate() error {
	return dara.Validate(s)
}

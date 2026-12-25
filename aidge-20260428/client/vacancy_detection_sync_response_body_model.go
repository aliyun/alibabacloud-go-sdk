// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVacancyDetectionSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *VacancyDetectionSyncResponseBody
	GetCode() *string
	SetData(v *VacancyDetectionSyncResponseBodyData) *VacancyDetectionSyncResponseBody
	GetData() *VacancyDetectionSyncResponseBodyData
	SetMessage(v string) *VacancyDetectionSyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *VacancyDetectionSyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *VacancyDetectionSyncResponseBody
	GetSuccess() *bool
}

type VacancyDetectionSyncResponseBody struct {
	// The error code.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The synchronous detection result for empty spaces.
	Data *VacancyDetectionSyncResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The returned message or failure description.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 70CBEFDF-BB17-1EB3-8A21-569F3124738F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s VacancyDetectionSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VacancyDetectionSyncResponseBody) GoString() string {
	return s.String()
}

func (s *VacancyDetectionSyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *VacancyDetectionSyncResponseBody) GetData() *VacancyDetectionSyncResponseBodyData {
	return s.Data
}

func (s *VacancyDetectionSyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *VacancyDetectionSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VacancyDetectionSyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *VacancyDetectionSyncResponseBody) SetCode(v string) *VacancyDetectionSyncResponseBody {
	s.Code = &v
	return s
}

func (s *VacancyDetectionSyncResponseBody) SetData(v *VacancyDetectionSyncResponseBodyData) *VacancyDetectionSyncResponseBody {
	s.Data = v
	return s
}

func (s *VacancyDetectionSyncResponseBody) SetMessage(v string) *VacancyDetectionSyncResponseBody {
	s.Message = &v
	return s
}

func (s *VacancyDetectionSyncResponseBody) SetRequestId(v string) *VacancyDetectionSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *VacancyDetectionSyncResponseBody) SetSuccess(v bool) *VacancyDetectionSyncResponseBody {
	s.Success = &v
	return s
}

func (s *VacancyDetectionSyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VacancyDetectionSyncResponseBodyData struct {
	// The JSON string of the coordinate array. An empty array [] is returned when no bounding boxes are detected.
	//
	// example:
	//
	// [[138,406,230,463]]
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The usage details. ProcessingCount is 1 for a successful call and 0 for a failed call.
	//
	// example:
	//
	// {"ProcessingCount":0}
	UsageMap map[string]*int64 `json:"UsageMap,omitempty" xml:"UsageMap,omitempty"`
}

func (s VacancyDetectionSyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s VacancyDetectionSyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *VacancyDetectionSyncResponseBodyData) GetResult() *string {
	return s.Result
}

func (s *VacancyDetectionSyncResponseBodyData) GetUsageMap() map[string]*int64 {
	return s.UsageMap
}

func (s *VacancyDetectionSyncResponseBodyData) SetResult(v string) *VacancyDetectionSyncResponseBodyData {
	s.Result = &v
	return s
}

func (s *VacancyDetectionSyncResponseBodyData) SetUsageMap(v map[string]*int64) *VacancyDetectionSyncResponseBodyData {
	s.UsageMap = v
	return s
}

func (s *VacancyDetectionSyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}

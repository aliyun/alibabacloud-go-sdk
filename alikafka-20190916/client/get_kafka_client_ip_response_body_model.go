// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKafkaClientIpResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int64) *GetKafkaClientIpResponseBody
	GetCode() *int64
	SetData(v *GetKafkaClientIpResponseBodyData) *GetKafkaClientIpResponseBody
	GetData() *GetKafkaClientIpResponseBodyData
	SetMessage(v string) *GetKafkaClientIpResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetKafkaClientIpResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetKafkaClientIpResponseBody
	GetSuccess() *bool
}

type GetKafkaClientIpResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *int64 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned result.
	Data *GetKafkaClientIpResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The message returned in the response.
	//
	// example:
	//
	// operation success.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// E57A8862-DF68-4055-8E55-B80CB4****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetKafkaClientIpResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetKafkaClientIpResponseBody) GoString() string {
	return s.String()
}

func (s *GetKafkaClientIpResponseBody) GetCode() *int64 {
	return s.Code
}

func (s *GetKafkaClientIpResponseBody) GetData() *GetKafkaClientIpResponseBodyData {
	return s.Data
}

func (s *GetKafkaClientIpResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetKafkaClientIpResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetKafkaClientIpResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetKafkaClientIpResponseBody) SetCode(v int64) *GetKafkaClientIpResponseBody {
	s.Code = &v
	return s
}

func (s *GetKafkaClientIpResponseBody) SetData(v *GetKafkaClientIpResponseBodyData) *GetKafkaClientIpResponseBody {
	s.Data = v
	return s
}

func (s *GetKafkaClientIpResponseBody) SetMessage(v string) *GetKafkaClientIpResponseBody {
	s.Message = &v
	return s
}

func (s *GetKafkaClientIpResponseBody) SetRequestId(v string) *GetKafkaClientIpResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetKafkaClientIpResponseBody) SetSuccess(v bool) *GetKafkaClientIpResponseBody {
	s.Success = &v
	return s
}

func (s *GetKafkaClientIpResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKafkaClientIpResponseBodyData struct {
	// Indicates whether the minor version is not the latest version. A value of true indicates that the minor version is not the latest.
	//
	// > If the minor version of your server is not the latest, the sampled logs may not be accurate enough, which ultimately leads to inaccurate collected IP information. Therefore, upgrade the minor version of your server as soon as possible.
	//
	// example:
	//
	// true
	Alert *bool                                 `json:"Alert,omitempty" xml:"Alert,omitempty"`
	Data  *GetKafkaClientIpResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The end time of the query result. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1716343502000
	EndDate *int64 `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The time range for querying client IP addresses.
	//
	// > The time range is 1 hour. If the specified start time and end time span more than 1 hour, only the data within 1 hour is queried.
	//
	// example:
	//
	// 1
	SearchTimeRange *int32 `json:"SearchTimeRange,omitempty" xml:"SearchTimeRange,omitempty"`
	// The start time of the query result. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1716343501000
	StartDate *int64 `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The maximum time range for querying client IP addresses, in days. The current limit is 7 days. If the interval between the start time and the end time exceeds 7 days, only the data within 7 days is returned.
	//
	// example:
	//
	// 7
	TimeLimitDay *int32 `json:"TimeLimitDay,omitempty" xml:"TimeLimitDay,omitempty"`
}

func (s GetKafkaClientIpResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetKafkaClientIpResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetKafkaClientIpResponseBodyData) GetAlert() *bool {
	return s.Alert
}

func (s *GetKafkaClientIpResponseBodyData) GetData() *GetKafkaClientIpResponseBodyDataData {
	return s.Data
}

func (s *GetKafkaClientIpResponseBodyData) GetEndDate() *int64 {
	return s.EndDate
}

func (s *GetKafkaClientIpResponseBodyData) GetSearchTimeRange() *int32 {
	return s.SearchTimeRange
}

func (s *GetKafkaClientIpResponseBodyData) GetStartDate() *int64 {
	return s.StartDate
}

func (s *GetKafkaClientIpResponseBodyData) GetTimeLimitDay() *int32 {
	return s.TimeLimitDay
}

func (s *GetKafkaClientIpResponseBodyData) SetAlert(v bool) *GetKafkaClientIpResponseBodyData {
	s.Alert = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyData) SetData(v *GetKafkaClientIpResponseBodyDataData) *GetKafkaClientIpResponseBodyData {
	s.Data = v
	return s
}

func (s *GetKafkaClientIpResponseBodyData) SetEndDate(v int64) *GetKafkaClientIpResponseBodyData {
	s.EndDate = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyData) SetSearchTimeRange(v int32) *GetKafkaClientIpResponseBodyData {
	s.SearchTimeRange = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyData) SetStartDate(v int64) *GetKafkaClientIpResponseBodyData {
	s.StartDate = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyData) SetTimeLimitDay(v int32) *GetKafkaClientIpResponseBodyData {
	s.TimeLimitDay = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyData) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKafkaClientIpResponseBodyDataData struct {
	Data []*GetKafkaClientIpResponseBodyDataDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
}

func (s GetKafkaClientIpResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s GetKafkaClientIpResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *GetKafkaClientIpResponseBodyDataData) GetData() []*GetKafkaClientIpResponseBodyDataDataData {
	return s.Data
}

func (s *GetKafkaClientIpResponseBodyDataData) SetData(v []*GetKafkaClientIpResponseBodyDataDataData) *GetKafkaClientIpResponseBodyDataData {
	s.Data = v
	return s
}

func (s *GetKafkaClientIpResponseBodyDataData) Validate() error {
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

type GetKafkaClientIpResponseBodyDataDataData struct {
	Data *GetKafkaClientIpResponseBodyDataDataDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Name *string                                       `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetKafkaClientIpResponseBodyDataDataData) String() string {
	return dara.Prettify(s)
}

func (s GetKafkaClientIpResponseBodyDataDataData) GoString() string {
	return s.String()
}

func (s *GetKafkaClientIpResponseBodyDataDataData) GetData() *GetKafkaClientIpResponseBodyDataDataDataData {
	return s.Data
}

func (s *GetKafkaClientIpResponseBodyDataDataData) GetName() *string {
	return s.Name
}

func (s *GetKafkaClientIpResponseBodyDataDataData) SetData(v *GetKafkaClientIpResponseBodyDataDataDataData) *GetKafkaClientIpResponseBodyDataDataData {
	s.Data = v
	return s
}

func (s *GetKafkaClientIpResponseBodyDataDataData) SetName(v string) *GetKafkaClientIpResponseBodyDataDataData {
	s.Name = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyDataDataData) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKafkaClientIpResponseBodyDataDataDataData struct {
	Data []*GetKafkaClientIpResponseBodyDataDataDataDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
}

func (s GetKafkaClientIpResponseBodyDataDataDataData) String() string {
	return dara.Prettify(s)
}

func (s GetKafkaClientIpResponseBodyDataDataDataData) GoString() string {
	return s.String()
}

func (s *GetKafkaClientIpResponseBodyDataDataDataData) GetData() []*GetKafkaClientIpResponseBodyDataDataDataDataData {
	return s.Data
}

func (s *GetKafkaClientIpResponseBodyDataDataDataData) SetData(v []*GetKafkaClientIpResponseBodyDataDataDataDataData) *GetKafkaClientIpResponseBodyDataDataDataData {
	s.Data = v
	return s
}

func (s *GetKafkaClientIpResponseBodyDataDataDataData) Validate() error {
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

type GetKafkaClientIpResponseBodyDataDataDataDataData struct {
	Ip  *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	Num *int64  `json:"Num,omitempty" xml:"Num,omitempty"`
}

func (s GetKafkaClientIpResponseBodyDataDataDataDataData) String() string {
	return dara.Prettify(s)
}

func (s GetKafkaClientIpResponseBodyDataDataDataDataData) GoString() string {
	return s.String()
}

func (s *GetKafkaClientIpResponseBodyDataDataDataDataData) GetIp() *string {
	return s.Ip
}

func (s *GetKafkaClientIpResponseBodyDataDataDataDataData) GetNum() *int64 {
	return s.Num
}

func (s *GetKafkaClientIpResponseBodyDataDataDataDataData) SetIp(v string) *GetKafkaClientIpResponseBodyDataDataDataDataData {
	s.Ip = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyDataDataDataDataData) SetNum(v int64) *GetKafkaClientIpResponseBodyDataDataDataDataData {
	s.Num = &v
	return s
}

func (s *GetKafkaClientIpResponseBodyDataDataDataDataData) Validate() error {
	return dara.Validate(s)
}

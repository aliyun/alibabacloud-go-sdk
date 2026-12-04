// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetricResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMetricResponseBodyData) *GetMetricResponseBody
	GetData() *GetMetricResponseBodyData
	SetErrorCode(v string) *GetMetricResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMetricResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMetricResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMetricResponseBody
	GetRequestId() *string
}

type GetMetricResponseBody struct {
	Data      *GetMetricResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                    `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                    `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                     `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                    `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMetricResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMetricResponseBody) GoString() string {
	return s.String()
}

func (s *GetMetricResponseBody) GetData() *GetMetricResponseBodyData {
	return s.Data
}

func (s *GetMetricResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMetricResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMetricResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMetricResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMetricResponseBody) SetData(v *GetMetricResponseBodyData) *GetMetricResponseBody {
	s.Data = v
	return s
}

func (s *GetMetricResponseBody) SetErrorCode(v string) *GetMetricResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMetricResponseBody) SetErrorMsg(v string) *GetMetricResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMetricResponseBody) SetHttpCode(v int32) *GetMetricResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMetricResponseBody) SetRequestId(v string) *GetMetricResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMetricResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMetricResponseBodyData struct {
	Category *string                             `json:"category,omitempty" xml:"category,omitempty"`
	Metrics  []*GetMetricResponseBodyDataMetrics `json:"metrics,omitempty" xml:"metrics,omitempty" type:"Repeated"`
	Name     *string                             `json:"name,omitempty" xml:"name,omitempty"`
	Period   *int64                              `json:"period,omitempty" xml:"period,omitempty"`
}

func (s GetMetricResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMetricResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMetricResponseBodyData) GetCategory() *string {
	return s.Category
}

func (s *GetMetricResponseBodyData) GetMetrics() []*GetMetricResponseBodyDataMetrics {
	return s.Metrics
}

func (s *GetMetricResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetMetricResponseBodyData) GetPeriod() *int64 {
	return s.Period
}

func (s *GetMetricResponseBodyData) SetCategory(v string) *GetMetricResponseBodyData {
	s.Category = &v
	return s
}

func (s *GetMetricResponseBodyData) SetMetrics(v []*GetMetricResponseBodyDataMetrics) *GetMetricResponseBodyData {
	s.Metrics = v
	return s
}

func (s *GetMetricResponseBodyData) SetName(v string) *GetMetricResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetMetricResponseBodyData) SetPeriod(v int64) *GetMetricResponseBodyData {
	s.Period = &v
	return s
}

func (s *GetMetricResponseBodyData) Validate() error {
	if s.Metrics != nil {
		for _, item := range s.Metrics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetMetricResponseBodyDataMetrics struct {
	Metric map[string]*string `json:"metric,omitempty" xml:"metric,omitempty"`
	Values [][]*float64       `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s GetMetricResponseBodyDataMetrics) String() string {
	return dara.Prettify(s)
}

func (s GetMetricResponseBodyDataMetrics) GoString() string {
	return s.String()
}

func (s *GetMetricResponseBodyDataMetrics) GetMetric() map[string]*string {
	return s.Metric
}

func (s *GetMetricResponseBodyDataMetrics) GetValues() [][]*float64 {
	return s.Values
}

func (s *GetMetricResponseBodyDataMetrics) SetMetric(v map[string]*string) *GetMetricResponseBodyDataMetrics {
	s.Metric = v
	return s
}

func (s *GetMetricResponseBodyDataMetrics) SetValues(v [][]*float64) *GetMetricResponseBodyDataMetrics {
	s.Values = v
	return s
}

func (s *GetMetricResponseBodyDataMetrics) Validate() error {
	return dara.Validate(s)
}

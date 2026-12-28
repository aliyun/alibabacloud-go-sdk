// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByTimeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*CountAlertHistoriesByTimeResponseBodyData) *CountAlertHistoriesByTimeResponseBody
	GetData() []*CountAlertHistoriesByTimeResponseBodyData
	SetRequestId(v string) *CountAlertHistoriesByTimeResponseBody
	GetRequestId() *string
}

type CountAlertHistoriesByTimeResponseBody struct {
	// The list of time series statistical data. Each element represents the data at a specific point in time.
	Data []*CountAlertHistoriesByTimeResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CountAlertHistoriesByTimeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByTimeResponseBody) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByTimeResponseBody) GetData() []*CountAlertHistoriesByTimeResponseBodyData {
	return s.Data
}

func (s *CountAlertHistoriesByTimeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CountAlertHistoriesByTimeResponseBody) SetData(v []*CountAlertHistoriesByTimeResponseBodyData) *CountAlertHistoriesByTimeResponseBody {
	s.Data = v
	return s
}

func (s *CountAlertHistoriesByTimeResponseBody) SetRequestId(v string) *CountAlertHistoriesByTimeResponseBody {
	s.RequestId = &v
	return s
}

func (s *CountAlertHistoriesByTimeResponseBody) Validate() error {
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

type CountAlertHistoriesByTimeResponseBodyData struct {
	// The value of the sub-grouping query field. If the value is null, it represents the total count at this point in time.
	//
	// example:
	//
	// CRITICAL
	SubGroupFieldValue *string `json:"subGroupFieldValue,omitempty" xml:"subGroupFieldValue,omitempty"`
	// The timestamp corresponding to the statistical data point.
	//
	// example:
	//
	// 1739866071668
	Ts *int64 `json:"ts,omitempty" xml:"ts,omitempty"`
	// The number of alert history records.
	//
	// example:
	//
	// 15
	Value *int64 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CountAlertHistoriesByTimeResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByTimeResponseBodyData) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByTimeResponseBodyData) GetSubGroupFieldValue() *string {
	return s.SubGroupFieldValue
}

func (s *CountAlertHistoriesByTimeResponseBodyData) GetTs() *int64 {
	return s.Ts
}

func (s *CountAlertHistoriesByTimeResponseBodyData) GetValue() *int64 {
	return s.Value
}

func (s *CountAlertHistoriesByTimeResponseBodyData) SetSubGroupFieldValue(v string) *CountAlertHistoriesByTimeResponseBodyData {
	s.SubGroupFieldValue = &v
	return s
}

func (s *CountAlertHistoriesByTimeResponseBodyData) SetTs(v int64) *CountAlertHistoriesByTimeResponseBodyData {
	s.Ts = &v
	return s
}

func (s *CountAlertHistoriesByTimeResponseBodyData) SetValue(v int64) *CountAlertHistoriesByTimeResponseBodyData {
	s.Value = &v
	return s
}

func (s *CountAlertHistoriesByTimeResponseBodyData) Validate() error {
	return dara.Validate(s)
}

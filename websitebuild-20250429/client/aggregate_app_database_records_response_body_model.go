// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAppDatabaseRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AggregateAppDatabaseRecordsResponseBody
	GetCode() *string
	SetData(v *AggregateAppDatabaseRecordsResponseBodyData) *AggregateAppDatabaseRecordsResponseBody
	GetData() *AggregateAppDatabaseRecordsResponseBodyData
	SetMessage(v string) *AggregateAppDatabaseRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *AggregateAppDatabaseRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AggregateAppDatabaseRecordsResponseBody
	GetSuccess() *bool
}

type AggregateAppDatabaseRecordsResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The aggregation results of the site content records.
	Data *AggregateAppDatabaseRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// You do not have permissions to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 2BF206B1-8ACB-48D1-9578-3BEF56881FC9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. For batch operations, also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AggregateAppDatabaseRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetData() *AggregateAppDatabaseRecordsResponseBodyData {
	return s.Data
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetCode(v string) *AggregateAppDatabaseRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetData(v *AggregateAppDatabaseRecordsResponseBodyData) *AggregateAppDatabaseRecordsResponseBody {
	s.Data = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetMessage(v string) *AggregateAppDatabaseRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetRequestId(v string) *AggregateAppDatabaseRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetSuccess(v bool) *AggregateAppDatabaseRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AggregateAppDatabaseRecordsResponseBodyData struct {
	// The grouping and aggregation results. Each row contains the grouping fields and the metrics named by the Alias parameter.
	Rows []map[string]interface{} `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
	// The list of available values summarized by product specification name.
	Specs []map[string]interface{} `json:"Specs,omitempty" xml:"Specs,omitempty" type:"Repeated"`
	// The list of distinct values for the specified field.
	Values []interface{} `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s AggregateAppDatabaseRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) GetRows() []map[string]interface{} {
	return s.Rows
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) GetSpecs() []map[string]interface{} {
	return s.Specs
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) GetValues() []interface{} {
	return s.Values
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) SetRows(v []map[string]interface{}) *AggregateAppDatabaseRecordsResponseBodyData {
	s.Rows = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) SetSpecs(v []map[string]interface{}) *AggregateAppDatabaseRecordsResponseBodyData {
	s.Specs = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) SetValues(v []interface{}) *AggregateAppDatabaseRecordsResponseBodyData {
	s.Values = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}

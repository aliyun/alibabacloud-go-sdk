// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestDataSourceConnectivityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConnectivity(v *TestDataSourceConnectivityResponseBodyConnectivity) *TestDataSourceConnectivityResponseBody
	GetConnectivity() *TestDataSourceConnectivityResponseBodyConnectivity
	SetRequestId(v string) *TestDataSourceConnectivityResponseBody
	GetRequestId() *string
}

type TestDataSourceConnectivityResponseBody struct {
	// The connectivity details.
	Connectivity *TestDataSourceConnectivityResponseBodyConnectivity `json:"Connectivity,omitempty" xml:"Connectivity,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 4CDF7B72-020B-542A-8465-21CFFA81****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s TestDataSourceConnectivityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TestDataSourceConnectivityResponseBody) GoString() string {
	return s.String()
}

func (s *TestDataSourceConnectivityResponseBody) GetConnectivity() *TestDataSourceConnectivityResponseBodyConnectivity {
	return s.Connectivity
}

func (s *TestDataSourceConnectivityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TestDataSourceConnectivityResponseBody) SetConnectivity(v *TestDataSourceConnectivityResponseBodyConnectivity) *TestDataSourceConnectivityResponseBody {
	s.Connectivity = v
	return s
}

func (s *TestDataSourceConnectivityResponseBody) SetRequestId(v string) *TestDataSourceConnectivityResponseBody {
	s.RequestId = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBody) Validate() error {
	if s.Connectivity != nil {
		if err := s.Connectivity.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TestDataSourceConnectivityResponseBodyConnectivity struct {
	// The detailed description when the connectivity test fails. This message is not returned when the connectivity test succeeds.
	//
	// example:
	//
	// Failed to connect to the database
	ConnectMessage *string `json:"ConnectMessage,omitempty" xml:"ConnectMessage,omitempty"`
	// The connectivity status after the test. Valid values:
	//
	// - Connectable: The data source is reachable.
	//
	// - ConfigError: The network is reachable, but the configuration is incorrect.
	//
	// - Unreachable: The data source is unreachable.
	//
	// - Unsupport: Other unsupported scenarios, such as the resource group being initialized.
	//
	// example:
	//
	// Connectable
	ConnectState *string `json:"ConnectState,omitempty" xml:"ConnectState,omitempty"`
	// The detailed logs for each stage of the connectivity test.
	DetailLogs []*TestDataSourceConnectivityResponseBodyConnectivityDetailLogs `json:"DetailLogs,omitempty" xml:"DetailLogs,omitempty" type:"Repeated"`
}

func (s TestDataSourceConnectivityResponseBodyConnectivity) String() string {
	return dara.Prettify(s)
}

func (s TestDataSourceConnectivityResponseBodyConnectivity) GoString() string {
	return s.String()
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) GetConnectMessage() *string {
	return s.ConnectMessage
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) GetConnectState() *string {
	return s.ConnectState
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) GetDetailLogs() []*TestDataSourceConnectivityResponseBodyConnectivityDetailLogs {
	return s.DetailLogs
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) SetConnectMessage(v string) *TestDataSourceConnectivityResponseBodyConnectivity {
	s.ConnectMessage = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) SetConnectState(v string) *TestDataSourceConnectivityResponseBodyConnectivity {
	s.ConnectState = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) SetDetailLogs(v []*TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) *TestDataSourceConnectivityResponseBodyConnectivity {
	s.DetailLogs = v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivity) Validate() error {
	if s.DetailLogs != nil {
		for _, item := range s.DetailLogs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TestDataSourceConnectivityResponseBodyConnectivityDetailLogs struct {
	// The code of the test item.
	//
	// example:
	//
	// validate_input_parameters
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The end time of the step. The value is a 13-digit number, such as 1730217604002.
	//
	// example:
	//
	// 1730217604002
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The name of the test step.
	//
	// example:
	//
	// Validate input parameters
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The start time of the step. The value is a 13-digit number, such as 1730217600001.
	//
	// example:
	//
	// 1730217600001
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) String() string {
	return dara.Prettify(s)
}

func (s TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) GoString() string {
	return s.String()
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) GetCode() *string {
	return s.Code
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) GetEndTime() *int64 {
	return s.EndTime
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) GetMessage() *string {
	return s.Message
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) GetStartTime() *int64 {
	return s.StartTime
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) SetCode(v string) *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs {
	s.Code = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) SetEndTime(v int64) *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs {
	s.EndTime = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) SetMessage(v string) *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs {
	s.Message = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) SetStartTime(v int64) *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs {
	s.StartTime = &v
	return s
}

func (s *TestDataSourceConnectivityResponseBodyConnectivityDetailLogs) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleActiveSQLRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *HandleActiveSQLRecordResponseBody
	GetDBInstanceId() *string
	SetRequestId(v string) *HandleActiveSQLRecordResponseBody
	GetRequestId() *string
	SetResults(v []*HandleActiveSQLRecordResponseBodyResults) *HandleActiveSQLRecordResponseBody
	GetResults() []*HandleActiveSQLRecordResponseBodyResults
	SetStatus(v string) *HandleActiveSQLRecordResponseBody
	GetStatus() *string
}

type HandleActiveSQLRecordResponseBody struct {
	// The instance ID.
	//
	// example:
	//
	// gp-bp***************
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The processing results of the active queries.
	Results []*HandleActiveSQLRecordResponseBodyResults `json:"Results,omitempty" xml:"Results,omitempty" type:"Repeated"`
	// The execution status of the API operation. Valid values:
	//
	// - **false**: The execution failed.
	//
	// - **true**: The execution succeeded.
	//
	// example:
	//
	// true
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s HandleActiveSQLRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s HandleActiveSQLRecordResponseBody) GoString() string {
	return s.String()
}

func (s *HandleActiveSQLRecordResponseBody) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *HandleActiveSQLRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *HandleActiveSQLRecordResponseBody) GetResults() []*HandleActiveSQLRecordResponseBodyResults {
	return s.Results
}

func (s *HandleActiveSQLRecordResponseBody) GetStatus() *string {
	return s.Status
}

func (s *HandleActiveSQLRecordResponseBody) SetDBInstanceId(v string) *HandleActiveSQLRecordResponseBody {
	s.DBInstanceId = &v
	return s
}

func (s *HandleActiveSQLRecordResponseBody) SetRequestId(v string) *HandleActiveSQLRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *HandleActiveSQLRecordResponseBody) SetResults(v []*HandleActiveSQLRecordResponseBodyResults) *HandleActiveSQLRecordResponseBody {
	s.Results = v
	return s
}

func (s *HandleActiveSQLRecordResponseBody) SetStatus(v string) *HandleActiveSQLRecordResponseBody {
	s.Status = &v
	return s
}

func (s *HandleActiveSQLRecordResponseBody) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type HandleActiveSQLRecordResponseBodyResults struct {
	// The process ID, which is the unique identifier of the active query SQL statement.
	//
	// example:
	//
	// 3003925
	Pid *string `json:"Pid,omitempty" xml:"Pid,omitempty"`
	// The status of the processing result. Valid values:
	//
	// - **false**: The processing failed.
	//
	// - **true**: The processing succeeded.
	//
	// example:
	//
	// true
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s HandleActiveSQLRecordResponseBodyResults) String() string {
	return dara.Prettify(s)
}

func (s HandleActiveSQLRecordResponseBodyResults) GoString() string {
	return s.String()
}

func (s *HandleActiveSQLRecordResponseBodyResults) GetPid() *string {
	return s.Pid
}

func (s *HandleActiveSQLRecordResponseBodyResults) GetStatus() *string {
	return s.Status
}

func (s *HandleActiveSQLRecordResponseBodyResults) SetPid(v string) *HandleActiveSQLRecordResponseBodyResults {
	s.Pid = &v
	return s
}

func (s *HandleActiveSQLRecordResponseBodyResults) SetStatus(v string) *HandleActiveSQLRecordResponseBodyResults {
	s.Status = &v
	return s
}

func (s *HandleActiveSQLRecordResponseBodyResults) Validate() error {
	return dara.Validate(s)
}

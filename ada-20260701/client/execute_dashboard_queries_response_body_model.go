// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteDashboardQueriesResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetExecutions(v []*ExecuteDashboardQueriesResponseBodyExecutions) *ExecuteDashboardQueriesResponseBody
  GetExecutions() []*ExecuteDashboardQueriesResponseBodyExecutions 
  SetRequestId(v string) *ExecuteDashboardQueriesResponseBody
  GetRequestId() *string 
}

type ExecuteDashboardQueriesResponseBody struct {
  // The list of execution receipts corresponding to each target query.
  // 
  // example:
  // 
  // [{"QueryId":"q_revenue_daily","ExecutionId":"dqe_exampleOpaqueExecutionToken01","Status":"QUEUED"}]
  Executions []*ExecuteDashboardQueriesResponseBodyExecutions `json:"Executions,omitempty" xml:"Executions,omitempty" type:"Repeated"`
  // The unique identity of the request. It is used for Tracing Analysis and troubleshooting.
  // 
  // example:
  // 
  // 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ExecuteDashboardQueriesResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExecuteDashboardQueriesResponseBody) GoString() string {
  return s.String()
}

func (s *ExecuteDashboardQueriesResponseBody) GetExecutions() []*ExecuteDashboardQueriesResponseBodyExecutions  {
  return s.Executions
}

func (s *ExecuteDashboardQueriesResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExecuteDashboardQueriesResponseBody) SetExecutions(v []*ExecuteDashboardQueriesResponseBodyExecutions) *ExecuteDashboardQueriesResponseBody {
  s.Executions = v
  return s
}

func (s *ExecuteDashboardQueriesResponseBody) SetRequestId(v string) *ExecuteDashboardQueriesResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExecuteDashboardQueriesResponseBody) Validate() error {
  if s.Executions != nil {
    for _, item := range s.Executions {
      if item != nil {
        if err := item.Validate(); err != nil {
          return err
        }
      }
    }
  }
  return nil
}

type ExecuteDashboardQueriesResponseBodyExecutions struct {
  // The query execution ID generated or reused for this submission. It is used to query the progress, read the results, or cancel the execution.
  // 
  // example:
  // 
  // dqe_exampleOpaqueExecutionToken01
  ExecutionId *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
  // The target logical query ID.
  // 
  // example:
  // 
  // q_revenue_daily
  QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
  // The status of the submission receipt. Valid values: `QUEUED` (queued for execution) and `REUSED` (reuses an existing successful result, no waiting required).
  // 
  // example:
  // 
  // QUEUED
  Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ExecuteDashboardQueriesResponseBodyExecutions) String() string {
  return dara.Prettify(s)
}

func (s ExecuteDashboardQueriesResponseBodyExecutions) GoString() string {
  return s.String()
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) GetExecutionId() *string  {
  return s.ExecutionId
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) GetQueryId() *string  {
  return s.QueryId
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) GetStatus() *string  {
  return s.Status
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) SetExecutionId(v string) *ExecuteDashboardQueriesResponseBodyExecutions {
  s.ExecutionId = &v
  return s
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) SetQueryId(v string) *ExecuteDashboardQueriesResponseBodyExecutions {
  s.QueryId = &v
  return s
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) SetStatus(v string) *ExecuteDashboardQueriesResponseBodyExecutions {
  s.Status = &v
  return s
}

func (s *ExecuteDashboardQueriesResponseBodyExecutions) Validate() error {
  return dara.Validate(s)
}


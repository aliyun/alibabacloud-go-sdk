// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageEvidenceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetLineageEvidenceResponseBodyData) *GetLineageEvidenceResponseBody
	GetData() *GetLineageEvidenceResponseBodyData
	SetRequestId(v string) *GetLineageEvidenceResponseBody
	GetRequestId() *string
}

type GetLineageEvidenceResponseBody struct {
	// The details of the lineage evidence. If no corresponding evidence is found, the details are empty.
	Data *GetLineageEvidenceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetLineageEvidenceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEvidenceResponseBody) GoString() string {
	return s.String()
}

func (s *GetLineageEvidenceResponseBody) GetData() *GetLineageEvidenceResponseBodyData {
	return s.Data
}

func (s *GetLineageEvidenceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLineageEvidenceResponseBody) SetData(v *GetLineageEvidenceResponseBodyData) *GetLineageEvidenceResponseBody {
	s.Data = v
	return s
}

func (s *GetLineageEvidenceResponseBody) SetRequestId(v string) *GetLineageEvidenceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLineageEvidenceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLineageEvidenceResponseBodyData struct {
	// The process ID of the lineage evidence, which corresponds to the ProcessId in the request.
	//
	// example:
	//
	// 202608061234567890
	ProcessId *string `json:"ProcessId,omitempty" xml:"ProcessId,omitempty"`
	// The raw SQL recorded in the evidence, which may contain comments and literals. If the evidence originates from Spark, this field is an empty string.
	//
	// example:
	//
	// INSERT INTO sales.order_summary SELECT order_id, amount FROM sales.orders
	RawSql *string `json:"RawSql,omitempty" xml:"RawSql,omitempty"`
}

func (s GetLineageEvidenceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEvidenceResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetLineageEvidenceResponseBodyData) GetProcessId() *string {
	return s.ProcessId
}

func (s *GetLineageEvidenceResponseBodyData) GetRawSql() *string {
	return s.RawSql
}

func (s *GetLineageEvidenceResponseBodyData) SetProcessId(v string) *GetLineageEvidenceResponseBodyData {
	s.ProcessId = &v
	return s
}

func (s *GetLineageEvidenceResponseBodyData) SetRawSql(v string) *GetLineageEvidenceResponseBodyData {
	s.RawSql = &v
	return s
}

func (s *GetLineageEvidenceResponseBodyData) Validate() error {
	return dara.Validate(s)
}

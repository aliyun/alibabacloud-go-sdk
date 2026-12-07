// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDiagnosisCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v int64) *GetDiagnosisCountRequest
	GetFrom() *int64
	SetTo(v int64) *GetDiagnosisCountRequest
	GetTo() *int64
}

type GetDiagnosisCountRequest struct {
	// The start time of the query, specified as a UNIX timestamp in seconds. The value must be greater than 0 and earlier than the value of to.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1735689600
	From *int64 `json:"from,omitempty" xml:"from,omitempty"`
	// The end time of the query, specified as a UNIX timestamp in seconds. The value must be greater than the value of from, and the difference between the two values must not exceed 604,800 seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1735776000
	To *int64 `json:"to,omitempty" xml:"to,omitempty"`
}

func (s GetDiagnosisCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDiagnosisCountRequest) GoString() string {
	return s.String()
}

func (s *GetDiagnosisCountRequest) GetFrom() *int64 {
	return s.From
}

func (s *GetDiagnosisCountRequest) GetTo() *int64 {
	return s.To
}

func (s *GetDiagnosisCountRequest) SetFrom(v int64) *GetDiagnosisCountRequest {
	s.From = &v
	return s
}

func (s *GetDiagnosisCountRequest) SetTo(v int64) *GetDiagnosisCountRequest {
	s.To = &v
	return s
}

func (s *GetDiagnosisCountRequest) Validate() error {
	return dara.Validate(s)
}

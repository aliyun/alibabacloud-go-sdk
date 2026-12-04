// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v int64) *GetJobCountRequest
	GetFrom() *int64
	SetStatus(v string) *GetJobCountRequest
	GetStatus() *string
	SetTo(v int64) *GetJobCountRequest
	GetTo() *int64
}

type GetJobCountRequest struct {
	// This parameter is required.
	From   *int64  `json:"from,omitempty" xml:"from,omitempty"`
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// This parameter is required.
	To *int64 `json:"to,omitempty" xml:"to,omitempty"`
}

func (s GetJobCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobCountRequest) GoString() string {
	return s.String()
}

func (s *GetJobCountRequest) GetFrom() *int64 {
	return s.From
}

func (s *GetJobCountRequest) GetStatus() *string {
	return s.Status
}

func (s *GetJobCountRequest) GetTo() *int64 {
	return s.To
}

func (s *GetJobCountRequest) SetFrom(v int64) *GetJobCountRequest {
	s.From = &v
	return s
}

func (s *GetJobCountRequest) SetStatus(v string) *GetJobCountRequest {
	s.Status = &v
	return s
}

func (s *GetJobCountRequest) SetTo(v int64) *GetJobCountRequest {
	s.To = &v
	return s
}

func (s *GetJobCountRequest) Validate() error {
	return dara.Validate(s)
}

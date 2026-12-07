// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubStatusHistoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSubStatusHistoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSubStatusHistoryResponse
	GetStatusCode() *int32
	SetBody(v *GetSubStatusHistoryResponseBody) *GetSubStatusHistoryResponse
	GetBody() *GetSubStatusHistoryResponseBody
}

type GetSubStatusHistoryResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSubStatusHistoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSubStatusHistoryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSubStatusHistoryResponse) GoString() string {
	return s.String()
}

func (s *GetSubStatusHistoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSubStatusHistoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSubStatusHistoryResponse) GetBody() *GetSubStatusHistoryResponseBody {
	return s.Body
}

func (s *GetSubStatusHistoryResponse) SetHeaders(v map[string]*string) *GetSubStatusHistoryResponse {
	s.Headers = v
	return s
}

func (s *GetSubStatusHistoryResponse) SetStatusCode(v int32) *GetSubStatusHistoryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSubStatusHistoryResponse) SetBody(v *GetSubStatusHistoryResponseBody) *GetSubStatusHistoryResponse {
	s.Body = v
	return s
}

func (s *GetSubStatusHistoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

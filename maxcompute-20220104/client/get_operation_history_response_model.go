// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperationHistoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetOperationHistoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetOperationHistoryResponse
	GetStatusCode() *int32
	SetBody(v *GetOperationHistoryResponseBody) *GetOperationHistoryResponse
	GetBody() *GetOperationHistoryResponseBody
}

type GetOperationHistoryResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetOperationHistoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetOperationHistoryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetOperationHistoryResponse) GoString() string {
	return s.String()
}

func (s *GetOperationHistoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetOperationHistoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetOperationHistoryResponse) GetBody() *GetOperationHistoryResponseBody {
	return s.Body
}

func (s *GetOperationHistoryResponse) SetHeaders(v map[string]*string) *GetOperationHistoryResponse {
	s.Headers = v
	return s
}

func (s *GetOperationHistoryResponse) SetStatusCode(v int32) *GetOperationHistoryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetOperationHistoryResponse) SetBody(v *GetOperationHistoryResponseBody) *GetOperationHistoryResponse {
	s.Body = v
	return s
}

func (s *GetOperationHistoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

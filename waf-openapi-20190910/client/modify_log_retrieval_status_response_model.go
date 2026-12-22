// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogRetrievalStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyLogRetrievalStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyLogRetrievalStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyLogRetrievalStatusResponseBody) *ModifyLogRetrievalStatusResponse
	GetBody() *ModifyLogRetrievalStatusResponseBody
}

type ModifyLogRetrievalStatusResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyLogRetrievalStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyLogRetrievalStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogRetrievalStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyLogRetrievalStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyLogRetrievalStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyLogRetrievalStatusResponse) GetBody() *ModifyLogRetrievalStatusResponseBody {
	return s.Body
}

func (s *ModifyLogRetrievalStatusResponse) SetHeaders(v map[string]*string) *ModifyLogRetrievalStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyLogRetrievalStatusResponse) SetStatusCode(v int32) *ModifyLogRetrievalStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyLogRetrievalStatusResponse) SetBody(v *ModifyLogRetrievalStatusResponseBody) *ModifyLogRetrievalStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyLogRetrievalStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveSharesFromExpressSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveSharesFromExpressSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveSharesFromExpressSyncResponse
	GetStatusCode() *int32
	SetBody(v *RemoveSharesFromExpressSyncResponseBody) *RemoveSharesFromExpressSyncResponse
	GetBody() *RemoveSharesFromExpressSyncResponseBody
}

type RemoveSharesFromExpressSyncResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveSharesFromExpressSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveSharesFromExpressSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveSharesFromExpressSyncResponse) GoString() string {
	return s.String()
}

func (s *RemoveSharesFromExpressSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveSharesFromExpressSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveSharesFromExpressSyncResponse) GetBody() *RemoveSharesFromExpressSyncResponseBody {
	return s.Body
}

func (s *RemoveSharesFromExpressSyncResponse) SetHeaders(v map[string]*string) *RemoveSharesFromExpressSyncResponse {
	s.Headers = v
	return s
}

func (s *RemoveSharesFromExpressSyncResponse) SetStatusCode(v int32) *RemoveSharesFromExpressSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveSharesFromExpressSyncResponse) SetBody(v *RemoveSharesFromExpressSyncResponseBody) *RemoveSharesFromExpressSyncResponse {
	s.Body = v
	return s
}

func (s *RemoveSharesFromExpressSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

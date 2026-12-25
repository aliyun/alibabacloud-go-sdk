// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSharesToExpressSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddSharesToExpressSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddSharesToExpressSyncResponse
	GetStatusCode() *int32
	SetBody(v *AddSharesToExpressSyncResponseBody) *AddSharesToExpressSyncResponse
	GetBody() *AddSharesToExpressSyncResponseBody
}

type AddSharesToExpressSyncResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddSharesToExpressSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddSharesToExpressSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s AddSharesToExpressSyncResponse) GoString() string {
	return s.String()
}

func (s *AddSharesToExpressSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddSharesToExpressSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddSharesToExpressSyncResponse) GetBody() *AddSharesToExpressSyncResponseBody {
	return s.Body
}

func (s *AddSharesToExpressSyncResponse) SetHeaders(v map[string]*string) *AddSharesToExpressSyncResponse {
	s.Headers = v
	return s
}

func (s *AddSharesToExpressSyncResponse) SetStatusCode(v int32) *AddSharesToExpressSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *AddSharesToExpressSyncResponse) SetBody(v *AddSharesToExpressSyncResponseBody) *AddSharesToExpressSyncResponse {
	s.Body = v
	return s
}

func (s *AddSharesToExpressSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

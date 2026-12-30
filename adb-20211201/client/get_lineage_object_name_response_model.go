// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageObjectNameResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLineageObjectNameResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLineageObjectNameResponse
	GetStatusCode() *int32
	SetBody(v *GetLineageObjectNameResponseBody) *GetLineageObjectNameResponse
	GetBody() *GetLineageObjectNameResponseBody
}

type GetLineageObjectNameResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLineageObjectNameResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLineageObjectNameResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLineageObjectNameResponse) GoString() string {
	return s.String()
}

func (s *GetLineageObjectNameResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLineageObjectNameResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLineageObjectNameResponse) GetBody() *GetLineageObjectNameResponseBody {
	return s.Body
}

func (s *GetLineageObjectNameResponse) SetHeaders(v map[string]*string) *GetLineageObjectNameResponse {
	s.Headers = v
	return s
}

func (s *GetLineageObjectNameResponse) SetStatusCode(v int32) *GetLineageObjectNameResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLineageObjectNameResponse) SetBody(v *GetLineageObjectNameResponseBody) *GetLineageObjectNameResponse {
	s.Body = v
	return s
}

func (s *GetLineageObjectNameResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

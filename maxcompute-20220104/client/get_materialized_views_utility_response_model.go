// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewsUtilityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMaterializedViewsUtilityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMaterializedViewsUtilityResponse
	GetStatusCode() *int32
	SetBody(v *GetMaterializedViewsUtilityResponseBody) *GetMaterializedViewsUtilityResponse
	GetBody() *GetMaterializedViewsUtilityResponseBody
}

type GetMaterializedViewsUtilityResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMaterializedViewsUtilityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMaterializedViewsUtilityResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityResponse) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMaterializedViewsUtilityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMaterializedViewsUtilityResponse) GetBody() *GetMaterializedViewsUtilityResponseBody {
	return s.Body
}

func (s *GetMaterializedViewsUtilityResponse) SetHeaders(v map[string]*string) *GetMaterializedViewsUtilityResponse {
	s.Headers = v
	return s
}

func (s *GetMaterializedViewsUtilityResponse) SetStatusCode(v int32) *GetMaterializedViewsUtilityResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponse) SetBody(v *GetMaterializedViewsUtilityResponseBody) *GetMaterializedViewsUtilityResponse {
	s.Body = v
	return s
}

func (s *GetMaterializedViewsUtilityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewsUtilityByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMaterializedViewsUtilityByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMaterializedViewsUtilityByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetMaterializedViewsUtilityByProjectResponseBody) *GetMaterializedViewsUtilityByProjectResponse
	GetBody() *GetMaterializedViewsUtilityByProjectResponseBody
}

type GetMaterializedViewsUtilityByProjectResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMaterializedViewsUtilityByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMaterializedViewsUtilityByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMaterializedViewsUtilityByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMaterializedViewsUtilityByProjectResponse) GetBody() *GetMaterializedViewsUtilityByProjectResponseBody {
	return s.Body
}

func (s *GetMaterializedViewsUtilityByProjectResponse) SetHeaders(v map[string]*string) *GetMaterializedViewsUtilityByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponse) SetStatusCode(v int32) *GetMaterializedViewsUtilityByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponse) SetBody(v *GetMaterializedViewsUtilityByProjectResponseBody) *GetMaterializedViewsUtilityByProjectResponse {
	s.Body = v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

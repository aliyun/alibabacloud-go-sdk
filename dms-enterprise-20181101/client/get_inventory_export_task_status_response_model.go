// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInventoryExportTaskStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetInventoryExportTaskStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetInventoryExportTaskStatusResponse
	GetStatusCode() *int32
	SetBody(v *GetInventoryExportTaskStatusResponseBody) *GetInventoryExportTaskStatusResponse
	GetBody() *GetInventoryExportTaskStatusResponseBody
}

type GetInventoryExportTaskStatusResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetInventoryExportTaskStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetInventoryExportTaskStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s GetInventoryExportTaskStatusResponse) GoString() string {
	return s.String()
}

func (s *GetInventoryExportTaskStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetInventoryExportTaskStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetInventoryExportTaskStatusResponse) GetBody() *GetInventoryExportTaskStatusResponseBody {
	return s.Body
}

func (s *GetInventoryExportTaskStatusResponse) SetHeaders(v map[string]*string) *GetInventoryExportTaskStatusResponse {
	s.Headers = v
	return s
}

func (s *GetInventoryExportTaskStatusResponse) SetStatusCode(v int32) *GetInventoryExportTaskStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponse) SetBody(v *GetInventoryExportTaskStatusResponseBody) *GetInventoryExportTaskStatusResponse {
	s.Body = v
	return s
}

func (s *GetInventoryExportTaskStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

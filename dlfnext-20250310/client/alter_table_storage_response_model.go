// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlterTableStorageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AlterTableStorageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AlterTableStorageResponse
	GetStatusCode() *int32
}

type AlterTableStorageResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s AlterTableStorageResponse) String() string {
	return dara.Prettify(s)
}

func (s AlterTableStorageResponse) GoString() string {
	return s.String()
}

func (s *AlterTableStorageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AlterTableStorageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AlterTableStorageResponse) SetHeaders(v map[string]*string) *AlterTableStorageResponse {
	s.Headers = v
	return s
}

func (s *AlterTableStorageResponse) SetStatusCode(v int32) *AlterTableStorageResponse {
	s.StatusCode = &v
	return s
}

func (s *AlterTableStorageResponse) Validate() error {
	return dara.Validate(s)
}

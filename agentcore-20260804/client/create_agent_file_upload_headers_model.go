// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileUploadHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *CreateAgentFileUploadHeaders
	GetCommonHeaders() map[string]*string
	SetIdempotencyKey(v string) *CreateAgentFileUploadHeaders
	GetIdempotencyKey() *string
}

type CreateAgentFileUploadHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The idempotency key for this operation. When retrying a timed-out request, reuse the original key and parameters.
	//
	// This parameter is required.
	//
	// example:
	//
	// file-op-01
	IdempotencyKey *string `json:"Idempotency-Key,omitempty" xml:"Idempotency-Key,omitempty"`
}

func (s CreateAgentFileUploadHeaders) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadHeaders) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *CreateAgentFileUploadHeaders) GetIdempotencyKey() *string {
	return s.IdempotencyKey
}

func (s *CreateAgentFileUploadHeaders) SetCommonHeaders(v map[string]*string) *CreateAgentFileUploadHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateAgentFileUploadHeaders) SetIdempotencyKey(v string) *CreateAgentFileUploadHeaders {
	s.IdempotencyKey = &v
	return s
}

func (s *CreateAgentFileUploadHeaders) Validate() error {
	return dara.Validate(s)
}

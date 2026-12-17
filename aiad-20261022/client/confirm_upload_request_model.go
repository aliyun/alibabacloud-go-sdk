// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfirmUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUploadRecordId(v string) *ConfirmUploadRequest
	GetUploadRecordId() *string
}

type ConfirmUploadRequest struct {
	// The upload record ID, which can be used to confirm the upload or reference the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// upl_5811457b1f3949239c7183159b67a2ec
	UploadRecordId *string `json:"UploadRecordId,omitempty" xml:"UploadRecordId,omitempty"`
}

func (s ConfirmUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfirmUploadRequest) GoString() string {
	return s.String()
}

func (s *ConfirmUploadRequest) GetUploadRecordId() *string {
	return s.UploadRecordId
}

func (s *ConfirmUploadRequest) SetUploadRecordId(v string) *ConfirmUploadRequest {
	s.UploadRecordId = &v
	return s
}

func (s *ConfirmUploadRequest) Validate() error {
	return dara.Validate(s)
}

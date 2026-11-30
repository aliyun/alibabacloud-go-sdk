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
	// 上传记录业务句柄；值是服务端返回的字符串，不是自增主键。
	//
	// This parameter is required.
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

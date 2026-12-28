// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSyntheticFileUploadURLRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *GetSyntheticFileUploadURLRequest
	GetFileName() *string
	SetFileType(v int32) *GetSyntheticFileUploadURLRequest
	GetFileType() *int32
	SetRegionId(v string) *GetSyntheticFileUploadURLRequest
	GetRegionId() *string
}

type GetSyntheticFileUploadURLRequest struct {
	// The original name of the file to be uploaded, which can include an extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// root-ca.crt
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The type code of the file to be uploaded. The server recognizes `0` (`NOOP`), `1` (CA certificate), and `2` (user certificate).
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	FileType *int32  `json:"FileType,omitempty" xml:"FileType,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetSyntheticFileUploadURLRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSyntheticFileUploadURLRequest) GoString() string {
	return s.String()
}

func (s *GetSyntheticFileUploadURLRequest) GetFileName() *string {
	return s.FileName
}

func (s *GetSyntheticFileUploadURLRequest) GetFileType() *int32 {
	return s.FileType
}

func (s *GetSyntheticFileUploadURLRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetSyntheticFileUploadURLRequest) SetFileName(v string) *GetSyntheticFileUploadURLRequest {
	s.FileName = &v
	return s
}

func (s *GetSyntheticFileUploadURLRequest) SetFileType(v int32) *GetSyntheticFileUploadURLRequest {
	s.FileType = &v
	return s
}

func (s *GetSyntheticFileUploadURLRequest) SetRegionId(v string) *GetSyntheticFileUploadURLRequest {
	s.RegionId = &v
	return s
}

func (s *GetSyntheticFileUploadURLRequest) Validate() error {
	return dara.Validate(s)
}

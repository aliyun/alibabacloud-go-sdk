// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlFileType interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *DownloadControlFileType
	GetCategory() *string
	SetFileId(v string) *DownloadControlFileType
	GetFileId() *string
	SetFormat(v string) *DownloadControlFileType
	GetFormat() *string
}

type DownloadControlFileType struct {
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	FileId   *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	Format   *string `json:"Format,omitempty" xml:"Format,omitempty"`
}

func (s DownloadControlFileType) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlFileType) GoString() string {
	return s.String()
}

func (s *DownloadControlFileType) GetCategory() *string {
	return s.Category
}

func (s *DownloadControlFileType) GetFileId() *string {
	return s.FileId
}

func (s *DownloadControlFileType) GetFormat() *string {
	return s.Format
}

func (s *DownloadControlFileType) SetCategory(v string) *DownloadControlFileType {
	s.Category = &v
	return s
}

func (s *DownloadControlFileType) SetFileId(v string) *DownloadControlFileType {
	s.FileId = &v
	return s
}

func (s *DownloadControlFileType) SetFormat(v string) *DownloadControlFileType {
	s.Format = &v
	return s
}

func (s *DownloadControlFileType) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataDiffsValue interface {
	dara.Model
	String() string
	GoString() string
	SetPath(v string) *DataDiffsValue
	GetPath() *string
	SetDiff(v string) *DataDiffsValue
	GetDiff() *string
	SetOriginalContent(v string) *DataDiffsValue
	GetOriginalContent() *string
	SetChangedContent(v string) *DataDiffsValue
	GetChangedContent() *string
}

type DataDiffsValue struct {
	// The file path.
	//
	// example:
	//
	// sql/my_job.sql
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The diff content.
	//
	// example:
	//
	// @@ -1 +1 @@
	//
	// -SELECT 	- FROM source_table
	//
	// +SELECT id, name FROM source_table
	Diff *string `json:"diff,omitempty" xml:"diff,omitempty"`
	// The original content.
	//
	// example:
	//
	// SELECT 	- FROM source_table
	OriginalContent *string `json:"originalContent,omitempty" xml:"originalContent,omitempty"`
	// The changed content.
	//
	// example:
	//
	// SELECT id, name FROM source_table
	ChangedContent *string `json:"changedContent,omitempty" xml:"changedContent,omitempty"`
}

func (s DataDiffsValue) String() string {
	return dara.Prettify(s)
}

func (s DataDiffsValue) GoString() string {
	return s.String()
}

func (s *DataDiffsValue) GetPath() *string {
	return s.Path
}

func (s *DataDiffsValue) GetDiff() *string {
	return s.Diff
}

func (s *DataDiffsValue) GetOriginalContent() *string {
	return s.OriginalContent
}

func (s *DataDiffsValue) GetChangedContent() *string {
	return s.ChangedContent
}

func (s *DataDiffsValue) SetPath(v string) *DataDiffsValue {
	s.Path = &v
	return s
}

func (s *DataDiffsValue) SetDiff(v string) *DataDiffsValue {
	s.Diff = &v
	return s
}

func (s *DataDiffsValue) SetOriginalContent(v string) *DataDiffsValue {
	s.OriginalContent = &v
	return s
}

func (s *DataDiffsValue) SetChangedContent(v string) *DataDiffsValue {
	s.ChangedContent = &v
	return s
}

func (s *DataDiffsValue) Validate() error {
	return dara.Validate(s)
}

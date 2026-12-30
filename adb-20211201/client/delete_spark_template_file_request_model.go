// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSparkTemplateFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DeleteSparkTemplateFileRequest
	GetDBClusterId() *string
	SetId(v int64) *DeleteSparkTemplateFileRequest
	GetId() *int64
}

type DeleteSparkTemplateFileRequest struct {
	// <props="china">The ID of the Enterprise Edition, Basic Edition, or Data Lakehouse Edition cluster.
	//
	// <props="intl">The ID of the Data Lakehouse Edition cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1y769u11748****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The ID of the template file to delete.
	//
	// > Call the [GetSparkTemplateFullTree](https://help.aliyun.com/document_detail/456205.html) operation to query the IDs of all existing template files.
	//
	// This parameter is required.
	//
	// example:
	//
	// 284
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s DeleteSparkTemplateFileRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSparkTemplateFileRequest) GoString() string {
	return s.String()
}

func (s *DeleteSparkTemplateFileRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DeleteSparkTemplateFileRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteSparkTemplateFileRequest) SetDBClusterId(v string) *DeleteSparkTemplateFileRequest {
	s.DBClusterId = &v
	return s
}

func (s *DeleteSparkTemplateFileRequest) SetId(v int64) *DeleteSparkTemplateFileRequest {
	s.Id = &v
	return s
}

func (s *DeleteSparkTemplateFileRequest) Validate() error {
	return dara.Validate(s)
}

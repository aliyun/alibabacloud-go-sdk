// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitIndexAddDocumentsJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryIds(v []*string) *SubmitIndexAddDocumentsJobRequest
	GetCategoryIds() []*string
	SetChunkMode(v string) *SubmitIndexAddDocumentsJobRequest
	GetChunkMode() *string
	SetChunkSize(v int32) *SubmitIndexAddDocumentsJobRequest
	GetChunkSize() *int32
	SetDocumentIds(v []*string) *SubmitIndexAddDocumentsJobRequest
	GetDocumentIds() []*string
	SetEnableHeaders(v bool) *SubmitIndexAddDocumentsJobRequest
	GetEnableHeaders() *bool
	SetExtra(v *SubmitIndexAddDocumentsJobRequestExtra) *SubmitIndexAddDocumentsJobRequest
	GetExtra() *SubmitIndexAddDocumentsJobRequestExtra
	SetIndexId(v string) *SubmitIndexAddDocumentsJobRequest
	GetIndexId() *string
	SetOverlapSize(v int32) *SubmitIndexAddDocumentsJobRequest
	GetOverlapSize() *int32
	SetSeparator(v string) *SubmitIndexAddDocumentsJobRequest
	GetSeparator() *string
	SetSourceType(v string) *SubmitIndexAddDocumentsJobRequest
	GetSourceType() *string
}

type SubmitIndexAddDocumentsJobRequest struct {
	// The list of category IDs.
	CategoryIds []*string `json:"CategoryIds,omitempty" xml:"CategoryIds,omitempty" type:"Repeated"`
	// <props="china">
	//
	// Specifies whether to enable custom chunking. This setting applies only to the files that you append in this request. For more information, see [Knowledge base](https://help.aliyun.com/document_detail/2807740.html). Valid values (you cannot specify multiple values at the same time):
	//
	// - **length**: chunk by length. The text is strictly chunked based on the ChunkSize and OverlapSize values that you specify. If you do not specify these two parameters, the system uses the default values (ChunkSize is 500 and OverlapSize is 100). Chunking by length does not support the Separator parameter. Even if you specify it, it does not take effect.
	//
	// - **page**: chunk by page. If you specify ChunkSize, it is taken into account during chunking. If you do not specify it, the default value 500 is used. Chunking by page does not support the OverlapSize and Separator parameters. Even if you specify them, they do not take effect.
	//
	// - **h1*	- to **h5**: chunk by heading of the corresponding level (h1 is the first-level heading, and so on. The deepest supported level is h5, which is the fifth-level heading). If you specify ChunkSize, it is taken into account during chunking. If you do not specify it, the default value 500 is used. Chunking by heading does not support the OverlapSize and Separator parameters. Even if you specify them, they do not take effect.
	//
	// - **regex**: chunk by regular expression. In this case, you must specify the Separator parameter. If you specify ChunkSize, it is taken into account during chunking. If you do not specify it, the default value 500 is used. Chunking by regular expression does not support the OverlapSize parameter. Even if you specify it, it does not take effect.
	//
	// The default value is empty, which indicates intelligent chunking.
	//
	//
	//
	//
	// <props="intl">
	//
	// > This parameter is not available. Do not specify this parameter.
	//
	// example:
	//
	// length
	ChunkMode *string `json:"ChunkMode,omitempty" xml:"ChunkMode,omitempty"`
	// <props="china">
	//
	// The chunk size, which is the maximum number of characters that you want each text chunk to contain. This setting applies only to the files that you append in this request. If the text exceeds this length:
	//
	// - **Intelligent chunking*	- (you do not specify chunkMode): the text is likely to be truncated.
	//
	// - **Custom chunking*	- (you specify chunkMode): the text is forcibly split.
	//
	// Valid values: 1 to 6000. If you do not specify this parameter, the default value 500 is used.
	//
	// For more information, see [Knowledge base](https://help.aliyun.com/document_detail/2807740.html).
	//
	// > Note that if you specify the ChunkSize parameter and set it to a value less than 100, you must specify the OverlapSize parameter. You can also choose not to specify these two parameters, and the system uses the default values.
	//
	//
	//
	// <props="intl">
	//
	// > This parameter is not available. Do not specify this parameter.
	//
	// example:
	//
	// 128
	ChunkSize *int32 `json:"ChunkSize,omitempty" xml:"ChunkSize,omitempty"`
	// The list of file IDs.
	DocumentIds []*string `json:"DocumentIds,omitempty" xml:"DocumentIds,omitempty" type:"Repeated"`
	// Specifies whether to enable header concatenation for Excel files. After this feature is enabled, the knowledge base treats the first row of data in all XLSX and XLS files as the header and automatically concatenates it to each text chunk (data row). This prevents the large language model from mistakenly treating the header as a normal data row.
	//
	//
	// > We recommend that you enable this feature only when all imported files are in XLSX or XLS format and contain headers. Otherwise, do not enable this feature.
	//
	// >
	//
	// Valid values:
	//
	// - true: enabled
	//
	// - false: disabled
	//
	// Default value: false.
	//
	// example:
	//
	// false
	EnableHeaders *bool `json:"EnableHeaders,omitempty" xml:"EnableHeaders,omitempty"`
	// The optional extended information, which contains the uniqueId string field.
	Extra *SubmitIndexAddDocumentsJobRequestExtra `json:"Extra,omitempty" xml:"Extra,omitempty" type:"Struct"`
	// The ID of the knowledge base, which is the Data.Id value returned by the **CreateIndex*	- operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 79c0alxxxx
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// <props="china">
	//
	// The chunk overlap size. This setting applies only to the files that you append in this request. It specifies the number of overlapping characters between the current text chunk and the previous text chunk. For more information, see [Knowledge base](https://help.aliyun.com/document_detail/2807740.html). Valid values: 0 to 1024.
	//
	// If you do not specify this parameter, the default value 100 is used.
	//
	// > Note that the value of OverlapSize must be less than the value of ChunkSize. Otherwise, chunking exceptions occur.
	//
	//
	//
	// <props="intl">
	//
	// > This parameter is not available. Do not specify this parameter.
	//
	// example:
	//
	// 16
	OverlapSize *int32 `json:"OverlapSize,omitempty" xml:"OverlapSize,omitempty"`
	// <props="china">
	//
	// The sentence separator. This parameter takes effect only when chunkMode is set to **regex**. Otherwise, it does not take effect even if you specify it. You can specify a regular expression (only one is supported) to split the file into small text chunks. For more information, see [Knowledge base](https://help.aliyun.com/document_detail/2807740.html).
	//
	// If you use intelligent chunking (you do not specify chunkMode), keep the default empty value.
	//
	//
	//
	// <props="intl">
	//
	// > This parameter is not available. Do not specify this parameter.
	//
	// example:
	//
	// (?<=。)
	Separator *string `json:"Separator,omitempty" xml:"Separator,omitempty"`
	// The type of the data source. Valid values:
	//
	// - DATA_CENTER_CATEGORY: category. This value indicates that all documents under a specified category in <props="china">[Application Data](https://bailian.console.aliyun.com/?tab=app#/data-center)<props="intl">[Application Data](https://modelstudio.console.alibabacloud.com/?tab=app#/data-center) are imported. You can import documents from multiple categories.
	//
	// - DATA_CENTER_FILE: document. This value indicates that specified files in <props="china">[Application Data](https://bailian.console.aliyun.com/?tab=app#/data-center)<props="intl">[Application Data](https://modelstudio.console.alibabacloud.com/?tab=app#/data-center) are imported. You can import multiple files.
	//
	// > If you set this parameter to DATA_CENTER_CATEGORY, you must specify the CategoryIds parameter. If you set this parameter to DATA_CENTER_FILE, you must specify the DocumentIds parameter.
	//
	// >
	//
	// This parameter is required.
	//
	// example:
	//
	// DATA_CENTER_FILE
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
}

func (s SubmitIndexAddDocumentsJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitIndexAddDocumentsJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitIndexAddDocumentsJobRequest) GetCategoryIds() []*string {
	return s.CategoryIds
}

func (s *SubmitIndexAddDocumentsJobRequest) GetChunkMode() *string {
	return s.ChunkMode
}

func (s *SubmitIndexAddDocumentsJobRequest) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *SubmitIndexAddDocumentsJobRequest) GetDocumentIds() []*string {
	return s.DocumentIds
}

func (s *SubmitIndexAddDocumentsJobRequest) GetEnableHeaders() *bool {
	return s.EnableHeaders
}

func (s *SubmitIndexAddDocumentsJobRequest) GetExtra() *SubmitIndexAddDocumentsJobRequestExtra {
	return s.Extra
}

func (s *SubmitIndexAddDocumentsJobRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *SubmitIndexAddDocumentsJobRequest) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *SubmitIndexAddDocumentsJobRequest) GetSeparator() *string {
	return s.Separator
}

func (s *SubmitIndexAddDocumentsJobRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *SubmitIndexAddDocumentsJobRequest) SetCategoryIds(v []*string) *SubmitIndexAddDocumentsJobRequest {
	s.CategoryIds = v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetChunkMode(v string) *SubmitIndexAddDocumentsJobRequest {
	s.ChunkMode = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetChunkSize(v int32) *SubmitIndexAddDocumentsJobRequest {
	s.ChunkSize = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetDocumentIds(v []*string) *SubmitIndexAddDocumentsJobRequest {
	s.DocumentIds = v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetEnableHeaders(v bool) *SubmitIndexAddDocumentsJobRequest {
	s.EnableHeaders = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetExtra(v *SubmitIndexAddDocumentsJobRequestExtra) *SubmitIndexAddDocumentsJobRequest {
	s.Extra = v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetIndexId(v string) *SubmitIndexAddDocumentsJobRequest {
	s.IndexId = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetOverlapSize(v int32) *SubmitIndexAddDocumentsJobRequest {
	s.OverlapSize = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetSeparator(v string) *SubmitIndexAddDocumentsJobRequest {
	s.Separator = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) SetSourceType(v string) *SubmitIndexAddDocumentsJobRequest {
	s.SourceType = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequest) Validate() error {
	if s.Extra != nil {
		if err := s.Extra.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitIndexAddDocumentsJobRequestExtra struct {
	// The custom unique identifier of the caller in the extended information.
	//
	// example:
	//
	// customer-123
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s SubmitIndexAddDocumentsJobRequestExtra) String() string {
	return dara.Prettify(s)
}

func (s SubmitIndexAddDocumentsJobRequestExtra) GoString() string {
	return s.String()
}

func (s *SubmitIndexAddDocumentsJobRequestExtra) GetUniqueId() *string {
	return s.UniqueId
}

func (s *SubmitIndexAddDocumentsJobRequestExtra) SetUniqueId(v string) *SubmitIndexAddDocumentsJobRequestExtra {
	s.UniqueId = &v
	return s
}

func (s *SubmitIndexAddDocumentsJobRequestExtra) Validate() error {
	return dara.Validate(s)
}

package store

// Store 聚合存储层全部子存储，作为存储层统一入口。
type Store struct {
	Question *QuestionStore
	Paper    *PaperStore
	Exam     *ExamStore
	User     *UserStore
	file     *exportFileStore
}

// New 创建存储层并加载持久化数据。
func New(dataDir string) (*Store, error) {
	fileStore := newJSONFileStore(dataDir)

	questions, err := newQuestionStore(fileStore)
	if err != nil {
		return nil, err
	}
	papers, err := newPaperStore(fileStore)
	if err != nil {
		return nil, err
	}
	exams, err := newExamStore(fileStore)
	if err != nil {
		return nil, err
	}
	users, err := newUserStore(fileStore)
	if err != nil {
		return nil, err
	}

	return &Store{
		Question: questions,
		Paper:    papers,
		Exam:     exams,
		User:     users,
		file:     newExportFileStore(dataDir),
	}, nil
}

// ReadExportFile 读取导出数据文件内容。
func (s *Store) ReadExportFile(fileName string) ([]byte, error) {
	return s.file.read(fileName)
}

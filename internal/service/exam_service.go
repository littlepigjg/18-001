package service

import (
	"errors"
	"time"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

var (
	// ErrExamNotFound 考试记录不存在。
	ErrExamNotFound = errors.New("考试记录不存在")
	// ErrExamSubmitted 考试已提交。
	ErrExamSubmitted = errors.New("该考试已提交判分")
	// ErrPaperNotPublished 试卷未发布。
	ErrPaperNotPublished = errors.New("试卷未发布，无法开始考试")
)

// ExamService 考试作答业务逻辑。
type ExamService struct {
	store  *store.Store
	papers *PaperService
	grader *GradeService
}

// NewExamService 创建考试服务。
func NewExamService(st *store.Store, papers *PaperService, grader *GradeService) *ExamService {
	return &ExamService{store: st, papers: papers, grader: grader}
}

// StartExam 开始考试：基于已发布试卷生成一份考试记录。
func (s *ExamService) StartExam(userID, paperID string) (*model.Exam, error) {
	paper, err := s.papers.GetPaper(paperID)
	if err != nil {
		return nil, err
	}
	if paper.Status != model.PaperPublished {
		return nil, ErrPaperNotPublished
	}
	exam := &model.Exam{
		ID:         newID("e"),
		UserID:     userID,
		PaperID:    paperID,
		Answers:    make([]model.AnswerItem, 0),
		Status:     model.ExamInProgress,
		TotalScore: paper.TotalScore,
		StartTime:  time.Now().Unix(),
	}
	if err := s.store.Exam.Create(exam); err != nil {
		return nil, err
	}
	return exam, nil
}

// SubmitExam 提交考试作答并自动判分。
func (s *ExamService) SubmitExam(examID string, answers []model.AnswerItem) (*model.Exam, error) {
	exam, ok := s.store.Exam.Get(examID)
	if !ok {
		return nil, ErrExamNotFound
	}
	if exam.Status == model.ExamGraded {
		return nil, ErrExamSubmitted
	}
	exam.Answers = answers
	exam.SubmitTime = time.Now().Unix()
	exam.Status = model.ExamSubmitted
	if err := s.grader.Grade(exam); err != nil {
		return nil, err
	}
	if err := s.store.Exam.Save(exam); err != nil {
		return nil, err
	}
	return exam, nil
}

// GetExam 获取考试记录。
func (s *ExamService) GetExam(examID string) (*model.Exam, error) {
	exam, ok := s.store.Exam.Get(examID)
	if !ok {
		return nil, ErrExamNotFound
	}
	return exam, nil
}

// ListUserExams 列出某用户的考试记录。
func (s *ExamService) ListUserExams(userID string) []*model.Exam {
	return s.store.Exam.ListByUser(userID)
}

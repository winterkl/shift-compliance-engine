package apperrors

type EmptyReportData struct{}

func (e *EmptyReportData) Error() string {
	return "Данные для построения отчета не найдены"
}

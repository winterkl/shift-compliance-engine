package petition_entity

// LocalRoleID :: Идентификатор локальной роли сотрудника в заявке
type LocalRoleID = int

const (
	// RoleOther :: Другой (Не участвует в заявке)
	RoleOther LocalRoleID = 0

	// RoleAuthor :: Автор заявки
	RoleAuthor LocalRoleID = 1

	// RoleOperator :: Оператор с которым идёт взаимодействие в заявке
	RoleOperator LocalRoleID = 2

	// RolePerformer :: Планировщик в заявке
	RolePerformer LocalRoleID = 3

	// RoleApprover :: Согласующий в заявке
	RoleApprover LocalRoleID = 4

	// RoleWatcher :: Наблюдатель в заявке
	RoleWatcher LocalRoleID = 5

	// RoleParticipant :: Откликнувшийся оператор в заявке на обмен сменами
	RoleParticipant LocalRoleID = 6
)

// LocalRoleList :: Слайс локальных ролей сотрудника в заявке
type LocalRoleList []LocalRoleID

// Contains :: Имеет ли сотрудник данную роль
func (lr LocalRoleList) Contains(roleID LocalRoleID) bool {
	for ix := range lr {
		if lr[ix] == roleID {
			return true
		}
	}
	return false
}

// ContainsSliceElem :: Имеет ли сотрудник данные роли
func (lr LocalRoleList) ContainsSliceElem(roleIDs ...LocalRoleID) bool {
	for ix := range roleIDs {
		if lr.Contains(roleIDs[ix]) {
			return true
		}
	}
	return false
}

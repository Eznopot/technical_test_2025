package algo

// UserNode représente un utilisateur et la liste des IDs de ses groupes.
type UserNode struct {
	UserID   uint
	GroupIDs []uint
}

// FindShortestPath trouve le chemin le plus court (liste d'IDs d'utilisateurs dans l'ordre)
// reliant startUserID à endUserID en fonction des groupes partagés.
// Deux utilisateurs sont connectés s'ils partagent au moins un groupe.
// Retourne nil s'il n'existe aucun chemin.
func FindShortestPath(users []UserNode, startUserID, endUserID uint) []uint {
	// À implémenter par le candidat (Indice : utiliser un parcours en largeur - BFS)
	return nil
}

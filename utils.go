package main

func findDocumentByID(id int) (Document, bool) {
	for _, doc := range documents {
		if doc.ID == id {
			return doc, true
		}
	}
	return Document{}, false
}

func canAccess(user User, doc Document) bool {
	if user.Role == "admin" {
		return true
	}
	return doc.Owner == user.Username
}

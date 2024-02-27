package funcs

// func containsMember(members []string, query string) bool {
// 	for _, member := range members {
// 		if strings.Contains(strings.ToLower(member), query) {
// 			return true
// 		}
// 	}
// 	return false
// }

// func containsLocation(concerts map[string][]string, query string) bool {
// 	for location := range concerts {
// 		if strings.Contains(strings.ToLower(location), query) {
// 			return true
// 		}
// 	}
// 	return false
// }

// func search(res http.ResponseWriter, req *http.Request) {
// 	query := strings.ToLower(req.FormValue("search"))
// 	result := []Band{}
// 	for _, v := range data {
// 		if strings.HasPrefix(strings.ToLower(v.Name), query) ||
// 			containsMember(v.Members, query) ||
// 			containsLocation(v.Concerts, query) ||
// 			strings.HasPrefix(strings.ToLower(v.FirstAlbum), query) ||
// 			strings.HasPrefix(strings.ToLower(fmt.Sprint(v.CreationDate)), query) {
// 			result = append(result, v)
// 		}
// 	}

// 	return result
// 	// Pass the filtered data to the template
// 	tmpl, err := template.ParseFiles("../html/homepage.html")
// 	if err != nil {
// 		internalserver(res, req)
// 		return
// 	}

// 	err = tmpl.Execute(res, result)
// 	if err != nil {
// 		internalserver(res, req)
// 		return
// 	}
// }

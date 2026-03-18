//!An interesting property of maps is that you can modify them without passing as an address to it (e.g &myMap)

package main

import "errors"

type Dictionary map[string]string

var Error1 = errors.New("could not find the word you were looking for")

func (d Dictionary) Search(word string) (string, error) {
	ans, found := d[word]

	if !found {
		return "", Error1
	}
	return ans, nil

}

// func Search(dictionary map[string]string, word string) string {
// 	return dictionary[word]
// }

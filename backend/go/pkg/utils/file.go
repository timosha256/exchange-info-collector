package utils

import (
	"bufio"
	"encoding/json"
	"log"
	"os"
)

func InitFileWriter(filename string) (*bufio.Writer, *os.File, error) {
	// var file *os.File
	// if _, err := os.Stat(filename); err != nil {
	// 	if file, err = os.Create(filename); err != nil {
	// 		log.Fatal("Could not create file %s: %w", filename, err)
	// 		return nil, file, err
	// 	}
	// }
	// defer file.Close()
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal("Could not create file %s: %w", filename, err)
		return nil, nil, err
	}

	writer := bufio.NewWriter(file)
	return writer, file, nil
}

func SaveToFile(filename string, s string) error {
	writer, file, err := InitFileWriter(filename)
	if err != nil {
		log.Fatal("Could not init writer %s: %w", filename, err)
		return err
	}
	defer file.Close()

	_, err = writer.WriteString(s)
	if err != nil {
		log.Fatal("Could not save string:", err)
		return err
	}

	if err := writer.Flush(); err != nil {
		log.Fatal("Could not flush writer:", err)
	}

	return nil
}

func SaveJSONToFile(filename string, data any) error {
	writer, file, err := InitFileWriter(filename)
	if err != nil {
		log.Fatal("Could not init writer %s: %w", filename, err)
		return err
	}
	defer file.Close()

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Fatal("Could not marshal data %s %w", filename, err)
		return err
	}

	_, err = writer.Write(jsonData)
	if err != nil {
		log.Fatal("Could not save JSON data:", err)
		return err
	}

	if err := writer.Flush(); err != nil {
		log.Fatal("Could not flush writer:", err)
	}

	return nil
}

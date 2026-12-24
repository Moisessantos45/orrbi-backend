package db

import (
	"encoding/json"
	"fmt"
	"log"
	"orrbi/internal/models"
	"os"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const locationsSeedFilePath = "docs/data/resultado_jerarquia.json"

type stateSeedItem struct {
	StateName string   `json:"state_name"`
	Natives   []string `json:"natives"`
}

type countrySeedItem struct {
	CountryName string          `json:"country_name"`
	States      []stateSeedItem `json:"states"`
}

type stateLookupKey struct {
	CountryID uint64
	Name      string
}

type cityLookupKey struct {
	StateID uint64
	Name    string
}

func SeedDatabase() error {
	if os.Getenv("INSERT_DATA") == "false" {
		log.Println("Seed de base de datos omitido en entorno de prueba")
		return nil
	}
	return SeedLocationsFromJSON(locationsSeedFilePath)
}

func SeedLocationsFromJSON(filePath string) error {
	var existingCities int64
	if err := DB.Model(&models.City{}).Count(&existingCities).Error; err != nil {
		return err
	}
	if existingCities > 0 {
		return nil
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Archivo de ubicaciones no encontrado (%s), omitiendo seed geográfico", filePath)
			return nil
		}
		return err
	}

	var payload []countrySeedItem
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("error decodificando %s: %w", filePath, err)
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		seenCountries := make(map[string]struct{}, len(payload))
		countriesToInsert := make([]models.Country, 0, len(payload))

		for _, c := range payload {
			name := strings.TrimSpace(c.CountryName)
			if name == "" {
				continue
			}
			if _, ok := seenCountries[name]; ok {
				continue
			}
			seenCountries[name] = struct{}{}
			countriesToInsert = append(countriesToInsert, models.Country{
				Name:   name,
				Active: true,
			})
		}

		if len(countriesToInsert) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "name"}},
				DoNothing: true,
			}).CreateInBatches(&countriesToInsert, 500).Error; err != nil {
				return fmt.Errorf("error insertando países: %w", err)
			}
		}

		var dbCountries []struct {
			ID   uint64
			Name string
		}
		if err := tx.Model(&models.Country{}).Select("id, name").Find(&dbCountries).Error; err != nil {
			return err
		}

		countryIDByName := make(map[string]uint64, len(dbCountries))
		for _, c := range dbCountries {
			countryIDByName[c.Name] = c.ID
		}

		seenStates := make(map[stateLookupKey]struct{}, 4096)
		statesToInsert := make([]models.State, 0, 4096)

		for _, c := range payload {
			countryID := countryIDByName[strings.TrimSpace(c.CountryName)]
			if countryID == 0 {
				continue
			}
			for _, s := range c.States {
				stateName := strings.TrimSpace(s.StateName)
				if stateName == "" {
					continue
				}
				key := stateLookupKey{CountryID: countryID, Name: stateName}
				if _, ok := seenStates[key]; ok {
					continue
				}
				seenStates[key] = struct{}{}
				statesToInsert = append(statesToInsert, models.State{
					CountryID: countryID,
					Name:      stateName,
					Active:    true,
				})
			}
		}

		if len(statesToInsert) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "country_id"}, {Name: "name"}},
				DoNothing: true,
			}).CreateInBatches(&statesToInsert, 1000).Error; err != nil {
				return fmt.Errorf("error insertando estados: %w", err)
			}
		}

		var dbStates []struct {
			ID        uint64
			CountryID uint64
			Name      string
		}
		if err := tx.Model(&models.State{}).Select("id, country_id, name").Find(&dbStates).Error; err != nil {
			return err
		}

		stateIDByKey := make(map[stateLookupKey]uint64, len(dbStates))
		for _, s := range dbStates {
			stateIDByKey[stateLookupKey{CountryID: s.CountryID, Name: s.Name}] = s.ID
		}

		seenCities := make(map[cityLookupKey]struct{}, 100000)
		citiesToInsert := make([]models.City, 0, 100000)

		for _, c := range payload {
			countryID := countryIDByName[strings.TrimSpace(c.CountryName)]
			if countryID == 0 {
				continue
			}
			for _, s := range c.States {
				stateID := stateIDByKey[stateLookupKey{
					CountryID: countryID,
					Name:      strings.TrimSpace(s.StateName),
				}]
				if stateID == 0 {
					continue
				}
				for _, rawCity := range s.Natives {
					cityName := strings.TrimSpace(rawCity)
					if cityName == "" {
						continue
					}
					key := cityLookupKey{StateID: stateID, Name: cityName}
					if _, ok := seenCities[key]; ok {
						continue
					}
					seenCities[key] = struct{}{}
					citiesToInsert = append(citiesToInsert, models.City{
						StateID: stateID,
						Name:    cityName,
						Active:  true,
					})
				}
			}
		}

		if len(citiesToInsert) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "state_id"}, {Name: "name"}},
				DoNothing: true,
			}).CreateInBatches(&citiesToInsert, 2000).Error; err != nil {
				return fmt.Errorf("error insertando ciudades: %w", err)
			}
		}

		log.Printf("Seed geográfico completado: %d países, %d estados, %d ciudades/municipios", len(countriesToInsert), len(statesToInsert), len(citiesToInsert))
		return nil
	})
}

package structexample

import (
	"fmt"
)

func HandleStructExample() {
	type EducationDetail struct {
		Name   string
		Degree string
	}

	type Education struct {
		ElementarySchool EducationDetail
		MiddleSchool     EducationDetail
		HighSchool       EducationDetail
		University       EducationDetail
	}

	type Identity struct {
		Name      string
		Photo     string
		Email     string
		Age       int
		Phone     string
		Marriage  bool
		Education Education
	}

	identity := Identity{
		Name:     "Aldi Dwi Ardyansah",
		Photo:    "aldi.jpg",
		Email:    "aldi@mail.com",
		Age:      28,
		Phone:    "123-456-7890",
		Marriage: true,
		Education: Education{
			ElementarySchool: EducationDetail{
				Name:   "SD Negeri Bantar Gebang II",
				Degree: "Elementary School Certificate",
			},
			MiddleSchool: EducationDetail{
				Name:   "SMP Negeri 10 Kota Bekasi",
				Degree: "Junior High School Certificate",
			},
			HighSchool: EducationDetail{
				Name:   "SMK Negeri 2 Kota Bekasi",
				Degree: "Software Engineering",
			},
			University: EducationDetail{
				Name:   "Universitas Gadjah Mada",
				Degree: "Bachelor of Philosophy",
			},
		},
	}

	fmt.Printf(
		"Name: %s\nPhoto: %s\nEmail: %s\nAge: %d\nPhone: %s\nMarriage: %t\nEducation:\n  Elementary School: %s (%s)\n  Middle School: %s (%s)\n  High School: %s (%s)\n  University: %s (%s)\n\n",
		identity.Name,
		identity.Photo,
		identity.Email,
		identity.Age,
		identity.Phone,
		identity.Marriage,
		identity.Education.ElementarySchool.Name, identity.Education.ElementarySchool.Degree,
		identity.Education.MiddleSchool.Name, identity.Education.MiddleSchool.Degree,
		identity.Education.HighSchool.Name, identity.Education.HighSchool.Degree,
		identity.Education.University.Name, identity.Education.University.Degree,
	)
}

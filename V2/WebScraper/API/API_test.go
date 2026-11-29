package API

import (
	"testing"

	webappAPI "github.com/mohammedarab1/thaqalaynapi/v2/webscraper/webappAPI"
)

func intPtr(value int) *int {
	return &value
}

func stringPtr(value string) *string {
	return &value
}

func TestGetHadithURLUsesBookVolumeURLPointer(t *testing.T) {
	tests := []struct {
		name              string
		bookURLPointer    int
		bookSectionNumber int
		chapterNumber     int
		hadithNumber      int
		want              string
	}{
		{
			name:              "Al-Kafi volume 1",
			bookURLPointer:    1,
			bookSectionNumber: 1,
			chapterNumber:     1,
			hadithNumber:      1,
			want:              "https://thaqalayn.net/hadith/1/1/1/1",
		},
		{
			name:              "Al-Kafi volume 2",
			bookURLPointer:    2,
			bookSectionNumber: 1,
			chapterNumber:     1,
			hadithNumber:      1,
			want:              "https://thaqalayn.net/hadith/2/1/1/1",
		},
		{
			name:              "Uyun akhbar al-Rida volume 2",
			bookURLPointer:    12,
			bookSectionNumber: 1,
			chapterNumber:     1,
			hadithNumber:      1,
			want:              "https://thaqalayn.net/hadith/12/1/1/1",
		},
		{
			name:              "Man La Yahduruh al-Faqih volume 2",
			bookURLPointer:    35,
			bookSectionNumber: 1,
			chapterNumber:     1,
			hadithNumber:      1,
			want:              "https://thaqalayn.net/hadith/35/1/1/1",
		},
		{
			name:              "Tahdhib al-Ahkam volume 4",
			bookURLPointer:    44,
			bookSectionNumber: 2,
			chapterNumber:     3,
			hadithNumber:      4,
			want:              "https://thaqalayn.net/hadith/44/2/3/4",
		},
		{
			name:              "Al-Kafi introduction section and chapter zero",
			bookURLPointer:    1,
			bookSectionNumber: 0,
			chapterNumber:     1,
			hadithNumber:      1,
			want:              "https://thaqalayn.net/hadith/1/0/1/1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := GetHadithURL(test.bookURLPointer, test.bookSectionNumber, test.chapterNumber, test.hadithNumber)
			if got != test.want {
				t.Fatalf("GetHadithURL() = %q, want %q", got, test.want)
			}
		})
	}
}

type fakeWebAppAPIService struct {
	book          *webappAPI.Book
	fetchedBookID int
}

func (f *fakeWebAppAPIService) FetchAllBookIds() (*webappAPI.Books, error) {
	return &webappAPI.Books{}, nil
}

func (f *fakeWebAppAPIService) FetchBook(bookID int) (*webappAPI.Book, error) {
	f.fetchedBookID = bookID
	return f.book, nil
}

func (f *fakeWebAppAPIService) FetchHadithsByChapter(bookID int, chapter int, bookSection int) (*webappAPI.Hadiths, error) {
	return &webappAPI.Hadiths{
		Hadiths: []webappAPI.Hadith{
			{
				Id:     intPtr(1),
				Number: intPtr(1),
				TextEn: stringPtr("English text"),
				TextAr: stringPtr("Arabic text"),
			},
		},
	}, nil
}

func TestFetchHadithsUsesRequestedBookVolumeForURL(t *testing.T) {
	service := &fakeWebAppAPIService{
		book: &webappAPI.Book{
			Book: &webappAPI.BookItem{
				Number:        intPtr(1),
				CurrentVolume: intPtr(2),
				VolumeCount:   intPtr(8),
				NameEn:        stringPtr("Al-Kāfi"),
				NameEnTl:      stringPtr("The Sufficient"),
				BlurbEn:       stringPtr("A collection of hadiths."),
				Author: webappAPI.Author{
					NameEn: "Shaykh Muḥammad b. Yaʿqūb al-Kulaynī (d. 329 AH)",
				},
				Translator: webappAPI.Author{
					NameEn: "Translator",
				},
				BookSections: []webappAPI.BookSection{
					{
						Name:          stringPtr("The Book of Belief and Disbelief"),
						SectionNumber: intPtr(1),
						Chapters: []webappAPI.Chapter{
							{
								Name:   stringPtr("The Clay from Which the Believers and Unbelievers Are Made"),
								Number: intPtr(1),
							},
						},
					},
				},
			},
		},
	}

	client := NewAPIClient(service)
	hadiths, _, _, err := client.FetchHadiths(2)
	if err != nil {
		t.Fatalf("FetchHadiths() returned an error: %v", err)
	}
	if len(hadiths) != 1 {
		t.Fatalf("FetchHadiths() returned %d hadiths, want 1", len(hadiths))
	}
	if service.fetchedBookID != 2 {
		t.Fatalf("FetchBook() was called with book ID %d, want 2", service.fetchedBookID)
	}
	wantURL := "https://thaqalayn.net/hadith/2/1/1/1"
	if hadiths[0].URL != wantURL {
		t.Fatalf("hadith URL = %q, want %q", hadiths[0].URL, wantURL)
	}
}

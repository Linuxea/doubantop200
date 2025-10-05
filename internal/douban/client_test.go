package douban

import (
	"os"
	"testing"
)

func TestParseListPage(t *testing.T) {
	f, err := os.Open("../../testdata/top250_sample.html")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	movies, err := parseListPage(f)
	if err != nil {
		t.Fatalf("parse list page: %v", err)
	}

	if len(movies) != 2 {
		t.Fatalf("expected 2 movies, got %d", len(movies))
	}

	first := movies[0]
	if first.Rank != 1 {
		t.Errorf("expected rank 1, got %d", first.Rank)
	}
	if first.Title != "肖申克的救赎" {
		t.Errorf("unexpected title: %q", first.Title)
	}
	if first.OriginalTitle != "The Shawshank Redemption" {
		t.Errorf("unexpected original title: %q", first.OriginalTitle)
	}
	if first.Year != "1994" {
		t.Errorf("unexpected year: %q", first.Year)
	}
	if len(first.Regions) != 1 || first.Regions[0] != "美国" {
		t.Errorf("unexpected regions: %#v", first.Regions)
	}
	if len(first.Genres) != 2 {
		t.Errorf("unexpected genres count: %#v", first.Genres)
	}
	if first.Rating != 9.7 {
		t.Errorf("unexpected rating: %v", first.Rating)
	}
	if first.Votes != 2597588 {
		t.Errorf("unexpected votes: %d", first.Votes)
	}
	if first.Quote != "希望让人自由。" {
		t.Errorf("unexpected quote: %q", first.Quote)
	}
	if len(first.Directors) == 0 {
		t.Errorf("expected directors, got none")
	}
	if first.DetailURL != "https://movie.douban.com/subject/1292052/" {
		t.Errorf("unexpected detail url: %q", first.DetailURL)
	}

	second := movies[1]
	if second.Rank != 2 {
		t.Errorf("expected rank 2, got %d", second.Rank)
	}
	if second.Title != "霸王别姬" {
		t.Errorf("unexpected second title: %q", second.Title)
	}
}

func TestParseDetailPage(t *testing.T) {
	f, err := os.Open("../../testdata/detail_sample.html")
	if err != nil {
		t.Fatalf("open detail fixture: %v", err)
	}
	defer f.Close()

	detail, err := parseDetailPage(f)
	if err != nil {
		t.Fatalf("parse detail: %v", err)
	}

	rawSummary := `一场谋杀案使银行家安迪（蒂姆·罗宾斯 Tim Robbins 饰）蒙冤入狱，谋害妻子及其情人的指控将他终身监禁。
在肖申克监狱的首次见面就让狱友瑞德（摩根·弗里曼 Morgan Freeman 饰）对他另眼相看。瑞德帮助他搞到一把石锤和一张丽塔海华丝，后来两人成为死党。
很快，安迪在监狱里显露才干，担当监狱图书馆管理员，并利用自己的金融知识帮助狱警洗黑钱，引起了狱长的注意，被招致地下帮狱长洗黑钱。
偶然一次，他和一个新入狱的小伙汤米（吉尔·贝罗斯 Gil Bellows 饰）结成好友，对方能作证帮他洗冤洗刷罪名。想起了一条逃生的途径，安迪展开了行动，然而狱长却对他做了极其残酷的事情……
安迪是否从此从人间蒸发？瑞德是否能实现自己的梦想？两人之间的友谊能否超越牢狱与时间，迎来新生？
影片改编自斯蒂芬·金的小说《丽塔·海华丝及肖申克监狱的救赎》。`
	expectedSummary := normalizeSpaces(rawSummary)
	if detail.Summary != expectedSummary {
		t.Errorf("unexpected summary: %q", detail.Summary)
	}
	if len(detail.Directors) != 1 || detail.Directors[0] != "弗兰克·德拉邦特" {
		t.Errorf("unexpected directors: %#v", detail.Directors)
	}
	if len(detail.Cast) != 2 {
		t.Errorf("unexpected cast: %#v", detail.Cast)
	}
	if len(detail.Genres) != 2 {
		t.Errorf("unexpected genres: %#v", detail.Genres)
	}
	if len(detail.Regions) != 1 || detail.Regions[0] != "美国" {
		t.Errorf("unexpected regions: %#v", detail.Regions)
	}
	if detail.Year != "1994" {
		t.Errorf("unexpected year: %q", detail.Year)
	}
}

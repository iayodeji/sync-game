package quiz

// Uni is a Nigerian university players can rep.
type Uni struct {
	ID    string `json:"id"`    // URL slug, e.g. "unilag"
	Short string `json:"short"` // what people call it, e.g. "UNILAG"
	Name  string `json:"name"`
	State string `json:"state"`
	Kind  string `json:"kind"` // federal, state or private
}

var unis = []Uni{
	// Federal
	{"ui", "UI", "University of Ibadan", "Oyo", "federal"},
	{"unilag", "UNILAG", "University of Lagos", "Lagos", "federal"},
	{"oau", "OAU", "Obafemi Awolowo University, Ile-Ife", "Osun", "federal"},
	{"unn", "UNN", "University of Nigeria, Nsukka", "Enugu", "federal"},
	{"abu", "ABU", "Ahmadu Bello University, Zaria", "Kaduna", "federal"},
	{"uniben", "UNIBEN", "University of Benin", "Edo", "federal"},
	{"unilorin", "UNILORIN", "University of Ilorin", "Kwara", "federal"},
	{"uniport", "UNIPORT", "University of Port Harcourt", "Rivers", "federal"},
	{"unical", "UNICAL", "University of Calabar", "Cross River", "federal"},
	{"unijos", "UNIJOS", "University of Jos", "Plateau", "federal"},
	{"buk", "BUK", "Bayero University Kano", "Kano", "federal"},
	{"unimaid", "UNIMAID", "University of Maiduguri", "Borno", "federal"},
	{"uniabuja", "UNIABUJA", "University of Abuja", "FCT", "federal"},
	{"uniuyo", "UNIUYO", "University of Uyo", "Akwa Ibom", "federal"},
	{"unizik", "UNIZIK", "Nnamdi Azikiwe University, Awka", "Anambra", "federal"},
	{"futa", "FUTA", "Federal University of Technology, Akure", "Ondo", "federal"},
	{"futminna", "FUTMINNA", "Federal University of Technology, Minna", "Niger", "federal"},
	{"futo", "FUTO", "Federal University of Technology, Owerri", "Imo", "federal"},
	{"funaab", "FUNAAB", "Federal University of Agriculture, Abeokuta", "Ogun", "federal"},
	{"mouau", "MOUAU", "Michael Okpara University of Agriculture, Umudike", "Abia", "federal"},
	{"udus", "UDUS", "Usmanu Danfodiyo University, Sokoto", "Sokoto", "federal"},
	{"atbu", "ATBU", "Abubakar Tafawa Balewa University, Bauchi", "Bauchi", "federal"},
	{"mautech", "MAUTECH", "Modibbo Adama University, Yola", "Adamawa", "federal"},
	{"fupre", "FUPRE", "Federal University of Petroleum Resources, Effurun", "Delta", "federal"},
	{"jostum", "JOSTUM", "Joseph Sarwuan Tarka University, Makurdi", "Benue", "federal"},
	{"fuoye", "FUOYE", "Federal University Oye-Ekiti", "Ekiti", "federal"},
	{"fulafia", "FULAFIA", "Federal University of Lafia", "Nasarawa", "federal"},
	{"fudma", "FUDMA", "Federal University Dutsin-Ma", "Katsina", "federal"},
	{"fuk", "FUK", "Federal University of Kashere", "Gombe", "federal"},
	{"funai", "AE-FUNAI", "Alex Ekwueme Federal University, Ndufu-Alike", "Ebonyi", "federal"},
	{"nda", "NDA", "Nigerian Defence Academy", "Kaduna", "federal"},
	{"noun", "NOUN", "National Open University of Nigeria", "FCT", "federal"},

	// State
	{"lasu", "LASU", "Lagos State University", "Lagos", "state"},
	{"lautech", "LAUTECH", "Ladoke Akintola University of Technology, Ogbomoso", "Oyo", "state"},
	{"oou", "OOU", "Olabisi Onabanjo University, Ago-Iwoye", "Ogun", "state"},
	{"aaua", "AAUA", "Adekunle Ajasin University, Akungba-Akoko", "Ondo", "state"},
	{"eksu", "EKSU", "Ekiti State University", "Ekiti", "state"},
	{"uniosun", "UNIOSUN", "Osun State University", "Osun", "state"},
	{"delsu", "DELSU", "Delta State University, Abraka", "Delta", "state"},
	{"esut", "ESUT", "Enugu State University of Science and Technology", "Enugu", "state"},
	{"ebsu", "EBSU", "Ebonyi State University", "Ebonyi", "state"},
	{"imsu", "IMSU", "Imo State University", "Imo", "state"},
	{"absu", "ABSU", "Abia State University, Uturu", "Abia", "state"},
	{"rsu", "RSU", "Rivers State University", "Rivers", "state"},
	{"aau", "AAU", "Ambrose Alli University, Ekpoma", "Edo", "state"},
	{"coou", "COOU", "Chukwuemeka Odumegwu Ojukwu University", "Anambra", "state"},
	{"kasu", "KASU", "Kaduna State University", "Kaduna", "state"},
	{"kwasu", "KWASU", "Kwara State University, Malete", "Kwara", "state"},
	{"tasued", "TASUED", "Tai Solarin University of Education, Ijagun", "Ogun", "state"},
	{"lasustech", "LASUSTECH", "Lagos State University of Science and Technology", "Lagos", "state"},
	{"aksu", "AKSU", "Akwa Ibom State University", "Akwa Ibom", "state"},
	{"nsuk", "NSUK", "Nasarawa State University, Keffi", "Nasarawa", "state"},
	{"bsu", "BSU", "Benue State University", "Benue", "state"},
	{"plasu", "PLASU", "Plateau State University, Bokkos", "Plateau", "state"},
	{"kust", "KUST", "Kano University of Science and Technology, Wudil", "Kano", "state"},
	{"unimed", "UNIMED", "University of Medical Sciences, Ondo", "Ondo", "state"},

	// Private
	{"covenant", "CU", "Covenant University", "Ogun", "private"},
	{"babcock", "BABCOCK", "Babcock University", "Ogun", "private"},
	{"landmark", "LMU", "Landmark University", "Kwara", "private"},
	{"abuad", "ABUAD", "Afe Babalola University", "Ekiti", "private"},
	{"bowen", "BOWEN", "Bowen University", "Osun", "private"},
	{"run", "RUN", "Redeemer's University", "Osun", "private"},
	{"aun", "AUN", "American University of Nigeria", "Adamawa", "private"},
	{"pau", "PAU", "Pan-Atlantic University", "Lagos", "private"},
	{"bells", "BELLS", "Bells University of Technology", "Ogun", "private"},
	{"nile", "NILE", "Nile University of Nigeria", "FCT", "private"},
	{"baze", "BAZE", "Baze University", "FCT", "private"},
	{"leadcity", "LCU", "Lead City University", "Oyo", "private"},
	{"caleb", "CALEB", "Caleb University", "Lagos", "private"},
	{"igbinedion", "IUO", "Igbinedion University, Okada", "Edo", "private"},
	{"madonna", "MADONNA", "Madonna University", "Anambra", "private"},
	{"veritas", "VERITAS", "Veritas University", "FCT", "private"},
	{"elizade", "ELIZADE", "Elizade University", "Ondo", "private"},
	{"acu", "ACU", "Ajayi Crowther University", "Oyo", "private"},
	{"biu", "BIU", "Benson Idahosa University", "Edo", "private"},
	{"gouni", "GOUNI", "Godfrey Okoye University", "Enugu", "private"},
}

var uniByID = func() map[string]Uni {
	m := make(map[string]Uni, len(unis))
	for _, u := range unis {
		m[u.ID] = u
	}
	return m
}()

// Unis lists every university in a stable order.
func Unis() []Uni { return unis }

// UniByID finds a university by its slug.
func UniByID(id string) (Uni, bool) { u, ok := uniByID[id]; return u, ok }

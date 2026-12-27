package practice

var bank = map[string][]Lesson{
	"French": {
		{"the present tense", []Example{
			{"I usually take the train to work.", "Je prends généralement le train pour aller au travail.", "Use « je prends » for a regular habit. The first-person form of prendre ends in s.", []string{"D'habitude, je prends le train pour aller au travail", "Je prends habituellement le train pour aller au travail", "Je prends généralement le train pour aller travailler", "Je prends normalement le train pour aller au travail", "Je prends d'habitude le train pour aller au travail", "Je prends généralement le train pour me rendre au travail", "En général, je prends le train pour aller au travail", "D’habitude je prends le train pour aller au travail"}},
			{"I take the bus.", "Je prends le bus.", "Use « prends » with je.", nil},
			{"I take a photo every morning.", "Je prends une photo chaque matin.", "Use « prendre une photo » for taking a picture.", []string{"Je prends une photo tous les matins"}},
			{"I take the train when it rains.", "Je prends le train quand il pleut.", "Use the present tense in both clauses for a habit.", []string{"Je prends le train lorsqu'il pleut"}},
		}},
		{"negation", []Example{
			{"I don't drink coffee in the evening.", "Je ne bois pas de café le soir.", "Put ne and pas around bois. Use de after the negative.", nil},
			{"I don't drink tea.", "Je ne bois pas de thé.", "Use « ne bois pas » around the verb.", nil},
			{"I don't eat meat.", "Je ne mange pas de viande.", "Use de after pas for an unspecified quantity.", nil},
			{"I don't eat meat because I prefer fish.", "Je ne mange pas de viande parce que je préfère le poisson.", "Keep ne and pas around mange in the first clause.", nil},
		}},
		{"the passé composé", []Example{
			{"We visited the museum yesterday.", "Nous avons visité le musée hier.", "Combine avons with the past participle visité.", []string{"Hier, nous avons visité le musée", "On a visité le musée hier"}},
			{"I ate.", "J'ai mangé.", "Use ai followed by mangé for a completed action.", nil},
			{"I bought bread this morning.", "J'ai acheté du pain ce matin.", "Use ai acheté for the completed purchase.", []string{"Ce matin, j'ai acheté du pain"}},
			{"I bought bread when I left work.", "J'ai acheté du pain quand j'ai quitté le travail.", "Use the passé composé for both completed actions.", nil},
		}},
		{"the near future", []Example{
			{"We are going to cook tonight.", "Nous allons cuisiner ce soir.", "Use allons followed by the infinitive cuisiner.", []string{"On va cuisiner ce soir"}},
			{"I'm going to sleep.", "Je vais dormir.", "Use vais followed by dormir.", nil},
			{"I'm going to call my sister.", "Je vais appeler ma sœur.", "Keep appeler in the infinitive after vais.", []string{"Je vais appeler ma soeur"}},
			{"I'm going to call my sister when I get home.", "Je vais appeler ma sœur quand je rentrerai.", "Use vais appeler for the plan and the future tense after quand.", nil},
		}},
	},
	"German": {
		{"the dative after mit", []Example{
			{"I'm going to the market with my sister.", "Ich gehe mit meiner Schwester zum Markt.", "Mit takes the dative. Use meiner with the feminine noun Schwester.", []string{"Ich gehe zum Markt mit meiner Schwester", "Ich gehe mit meiner Schwester auf den Markt"}},
			{"I'm coming with my sister.", "Ich komme mit meiner Schwester.", "Use meiner after mit with Schwester.", nil},
			{"I'm travelling with a friend.", "Ich reise mit einem Freund.", "Use einem for a masculine noun after mit.", []string{"Ich reise mit einer Freundin"}},
			{"I'm travelling with a friend because I don't like travelling alone.", "Ich reise mit einem Freund, weil ich nicht gern allein reise.", "Use einem after mit and place reise last after weil.", nil},
		}},
		{"verb position", []Example{
			{"Tomorrow I'm working from home.", "Morgen arbeite ich von zu Hause aus.", "Put the conjugated verb second after Morgen.", []string{"Morgen arbeite ich von zu Hause", "Morgen arbeite ich von zuhause aus", "Ich arbeite morgen von zu Hause aus"}},
			{"Today I'm working.", "Heute arbeite ich.", "Put arbeite directly after Heute.", []string{"Ich arbeite heute"}},
			{"In the evening I read a book.", "Abends lese ich ein Buch.", "Place lese before ich when Abends comes first.", []string{"Am Abend lese ich ein Buch", "Ich lese abends ein Buch"}},
			{"Tomorrow I'm working from home because it is raining.", "Morgen arbeite ich von zu Hause aus, weil es regnet.", "Keep arbeite second and put regnet last in the weil clause.", nil},
		}},
		{"the perfect tense", []Example{
			{"I bought bread yesterday.", "Ich habe gestern Brot gekauft.", "Use habe and place gekauft at the end.", []string{"Gestern habe ich Brot gekauft"}},
			{"I ate.", "Ich habe gegessen.", "Combine habe with gegessen.", nil},
			{"We watched a film.", "Wir haben einen Film gesehen.", "Use haben with the past participle gesehen.", []string{"Wir haben einen Film angeschaut"}},
			{"I bought bread before I went home.", "Ich habe Brot gekauft, bevor ich nach Hause gegangen bin.", "Use habe with gekauft and bin with gegangen.", nil},
		}},
		{"modal verbs", []Example{
			{"I have to get up early tomorrow.", "Ich muss morgen früh aufstehen.", "Place the infinitive aufstehen at the end after muss.", []string{"Morgen muss ich früh aufstehen"}},
			{"I have to go.", "Ich muss gehen.", "Use muss with the infinitive gehen.", nil},
			{"We have to wait here.", "Wir müssen hier warten.", "Use müssen with wir and put warten last.", nil},
			{"We have to wait here until the bus arrives.", "Wir müssen hier warten, bis der Bus kommt.", "Put warten at the end of the main clause.", nil},
		}},
	},
}

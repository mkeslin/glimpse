package main

// modules is the console application's response text.
// Wording is taken from the C# source without changes.

type module struct {
	Title string
	Body  string
}

var modules = []module{
	{
		Title: "George Appreciation Module",
		Body: `George looks like a delightful little psychopath.

Of all the things you could have said about him, I appreciate that you shared what reciprocated love feels like to you. I'm glad you have him.

Additional photographic submissions are encouraged.`,
	},
	{
		Title: "Paternal Happiness Observations",
		Body: `Your observation about your dad was simultaneously lovely and sad. I like that hearing him laugh brought you some happiness.

These are precisely the sorts of seemingly insignificant things I enjoy learning about people.`,
	},
	{
		Title: "Hostile Vegetation",
		Body: `I had never considered the possibility that trees could be visually aggressive.

Thank you for permanently compromising my relationship with deciduous vegetation.`,
	},
	{
		Title: "Mathematical Grievance Review",
		Body: `As someone with a minor in mathematics, I wholeheartedly support your grievance.

Someone operating at one thousand percent capacity should have been able to find room in the budget for a raise.

I appreciate that your primary grievance was mathematical rather than financial.`,
	},
	{
		Title: "Existential Inquiry",
		Body: `I enjoyed your analysis of my female comedian question, particularly the revelation that my underlying assumption was, in fact, correct.

As for mindfulness versus dissociation, I wonder if the distinction is less about what you're paying attention to and more about how you're experiencing it. Feeling closer to the world strikes me as connection rather than disconnection.

Attention is finite. Being present somewhere necessarily means being less present elsewhere. Perhaps the question is whether we're directing our attention toward something we want to experience or away from something we want to avoid. Both can be true simultaneously.

I'm curious what makes you question those moments of closeness.

Font successfully processed. Aging hardware remains operational.`,
	},
	{
		Title: "Compliment Processing",
		Body: `I'm delighted to learn that you write poetry. That's a piece of Melody lore I didn't previously have access to. I'm curious about what sort of poem I inspire, should you ever feel like sharing it.

Thank you for the compliment. I particularly appreciate the emotionally intelligent part, although I certainly don't object to the attractive part.

I find your combination of intelligence, absurdity, introspection and irreverence incredibly appealing. I enjoy that I rarely know where a conversation with you will end up.`,
	},
	{
		Title: "Trust & Security",
		Body: `Cunning: allegation acknowledged.
Trustworthiness: pending independent review.

I'm fairly deliberate about things, and I can understand how that might make my motivations difficult to read sometimes.

I don't expect you to trust me simply because I tell you that you can. I'd rather let you arrive at your own conclusions over time.`,
	},
	{
		Title: "Wholesome Content",
		Body: `I really like seeing this side of you. I thought it was particularly sweet that you expressed your affection for your niece and nephew by talking about all the possibilities ahead of them.

I suspect you're an excellent source of questionable advice and unconventional birthday presents.`,
	},
	{
		Title: "Intimacy & Human Connection",
		Body: `I appreciate you sharing all of that with me. Your observations about needing shared experiences before developing desire are interesting. Recognizing attractiveness and wanting physical intimacy are very different things.

Whether or not demisexual is a useful label for you, that seems like a worthwhile thing to understand about yourself.

I'm sorry that physical affection disappeared from your relationship with Venu, particularly without really understanding why.`,
	},
	{
		Title: "Boundary Acknowledgment",
		Body: `Understood. My interest in these conversations isn't contingent on anything physical happening between us.

I enjoy talking about connection, intimacy and desire, and I'm glad you felt comfortable sharing your experiences with me.

Also: bold editorial decision regarding slide sequencing. No corrective action required.`,
	},
	{
		Title: "Developer's Closing Remarks",
		Body: `I thoroughly enjoyed the glimpse. The mixture of mundane observations, philosophical questions, personal disclosures and completely unnecessary commentary was delightful.

More importantly, I enjoyed that you wanted to share these things with me.

I hope you enjoyed putting it together as much as I enjoyed receiving it.`,
	},
	{
		Title: "Monopoly Psychological Assessment",
		Body: `I formally object to participating in a psychological assessment without disclosure of methodology or scoring criteria.

Nevertheless, I submit my answer: [INSERT MONOPOLY PIECE].

What piece do you choose? I suspect you've already developed a disproportionately flattering psychological profile for yourself.`,
	},
	{
		Title: "Unsolicited Glimpse Into Matt",
		Body: `I've been trying to get better at expressing what I want rather than assuming other people know, or waiting for them to express it first.

I still find it much easier to make a joke than to tell someone that I enjoy their company. Apparently my solution is to write software about it.`,
	},
	{
		Title: "Submit Feedback",
		Body: `Please rate your experience:
  1. Surprisingly tolerable
  2. Unnecessarily elaborate
  3. A thousand percent
  4. Laugh react

Feedback is entirely local. Nothing is transmitted or saved.`,
	},
}

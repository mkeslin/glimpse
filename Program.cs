using System.Text;

Console.OutputEncoding = Encoding.UTF8;
var modules = new (string Title, string Body)[]
{
    ("George Appreciation Module", """
    George looks like a delightful little psychopath.

    Of all the things you could have said about him, I appreciate that you shared what reciprocated love feels like to you. I'm glad you have him.

    Additional photographic submissions are encouraged.
    """),
    ("Paternal Happiness Observations", """
    Your observation about your dad was simultaneously lovely and sad. I like that hearing him laugh brought you some happiness.

    These are precisely the sorts of seemingly insignificant things I enjoy learning about people.
    """),
    ("Hostile Vegetation", """
    I had never considered the possibility that trees could be visually aggressive.

    Thank you for permanently compromising my relationship with deciduous vegetation.
    """),
    ("Mathematical Grievance Review", """
    As someone with a minor in mathematics, I wholeheartedly support your grievance.

    Someone operating at one thousand percent capacity should have been able to find room in the budget for a raise.

    I appreciate that your primary grievance was mathematical rather than financial.
    """),
    ("Existential Inquiry", """
    I enjoyed your analysis of my female comedian question, particularly the revelation that my underlying assumption was, in fact, correct.

    As for mindfulness versus dissociation, I wonder if the distinction is less about what you're paying attention to and more about how you're experiencing it. Feeling closer to the world strikes me as connection rather than disconnection.

    Attention is finite. Being present somewhere necessarily means being less present elsewhere. Perhaps the question is whether we're directing our attention toward something we want to experience or away from something we want to avoid. Both can be true simultaneously.

    I'm curious what makes you question those moments of closeness.

    Font successfully processed. Aging hardware remains operational.
    """),
    ("Compliment Processing", """
    I'm delighted to learn that you write poetry. That's a piece of Melody lore I didn't previously have access to. I'm curious about what sort of poem I inspire, should you ever feel like sharing it.

    Thank you for the compliment. I particularly appreciate the emotionally intelligent part, although I certainly don't object to the attractive part.

    I find your combination of intelligence, absurdity, introspection and irreverence incredibly appealing. I enjoy that I rarely know where a conversation with you will end up.
    """),
    ("Trust & Security", """
    Cunning: allegation acknowledged.
    Trustworthiness: pending independent review.

    I'm fairly deliberate about things, and I can understand how that might make my motivations difficult to read sometimes.

    I don't expect you to trust me simply because I tell you that you can. I'd rather let you arrive at your own conclusions over time.
    """),
    ("Wholesome Content", """
    I really like seeing this side of you. I thought it was particularly sweet that you expressed your affection for your niece and nephew by talking about all the possibilities ahead of them.

    I suspect you're an excellent source of questionable advice and unconventional birthday presents.
    """),
    ("Intimacy & Human Connection", """
    I appreciate you sharing all of that with me. Your observations about needing shared experiences before developing desire are interesting. Recognizing attractiveness and wanting physical intimacy are very different things.

    Whether or not demisexual is a useful label for you, that seems like a worthwhile thing to understand about yourself.

    I'm sorry that physical affection disappeared from your relationship with Venu, particularly without really understanding why.
    """),
    ("Boundary Acknowledgment", """
    Understood. My interest in these conversations isn't contingent on anything physical happening between us.

    I enjoy talking about connection, intimacy and desire, and I'm glad you felt comfortable sharing your experiences with me.

    Also: bold editorial decision regarding slide sequencing. No corrective action required.
    """),
    ("Developer's Closing Remarks", """
    I thoroughly enjoyed the glimpse. The mixture of mundane observations, philosophical questions, personal disclosures and completely unnecessary commentary was delightful.

    More importantly, I enjoyed that you wanted to share these things with me.

    I hope you enjoyed putting it together as much as I enjoyed receiving it.
    """),
    ("Monopoly Psychological Assessment", """
    I formally object to participating in a psychological assessment without disclosure of methodology or scoring criteria.

    Nevertheless, I submit my answer: [INSERT MONOPOLY PIECE].

    What piece do you choose? I suspect you've already developed a disproportionately flattering psychological profile for yourself.
    """),
    ("Unsolicited Glimpse Into Matt", """
    I've been trying to get better at expressing what I want rather than assuming other people know, or waiting for them to express it first.

    I still find it much easier to make a joke than to tell someone that I enjoy their company. Apparently my solution is to write software about it.
    """),
    ("Submit Feedback", """
    Please rate your experience:
      1. Surprisingly tolerable
      2. Unnecessarily elaborate
      3. A thousand percent
      4. Laugh react

    Feedback is entirely local. Nothing is transmitted or saved.
    """)
};
var visited = new HashSet<int>();
void Header(string title) {
    if (!Console.IsOutputRedirected) Console.Clear();
    Console.ForegroundColor = ConsoleColor.Cyan;
    Console.WriteLine("GLIMPSE // HUMAN INTERACTION ENGINE v0.2.0-beta");
    Console.WriteLine(new string('─', 60));
    Console.WriteLine(title);
    Console.ResetColor();
    Console.WriteLine();
}
void Pause() { Console.WriteLine("\nPress Enter to continue."); Console.ReadLine(); }
Header("Developed for Melody Rowell");
Console.WriteLine("[OK] Sarcasm module loaded\n[OK] Intellectual curiosity enabled\n[OK] Alcohol not required\n[!!] Cunning allegation received\n\nExpected deliverable: cat picture.\nActual deliverable: twelve-slide exploration of the human condition.\nParticipant satisfaction is exceptionally high.\n\nThis application is offline. No input is saved or transmitted.");
Pause();
int? next = null;
while (true) {
    if (next is null) {
        Header("Select a module");
        for (int i = 0; i < modules.Length; i++)
            Console.WriteLine($" {(visited.Contains(i) ? "✓" : " ")} {i+1:00}. {modules[i].Title}");
        Console.WriteLine($"\n 00. Exit\n\nProgress: {visited.Count}/{modules.Length}\n");
        Console.Write("Selection: ");
        var input = Console.ReadLine()?.Trim().ToUpperInvariant();
        if (input is null or "0" or "00" or "EXIT") break;
        if (input is "GEORGE" or "OSCAR" or "MODICUM") {
            Header("Undocumented feature");
            Console.WriteLine(input switch { "GEORGE" => "George has administrative privileges.", "OSCAR" => "Best case status acknowledged.", _ => "Current level of interest: greater than a modicum." });
            Pause(); continue;
        }
        if (!int.TryParse(input, out int number) || number < 1 || number > modules.Length) continue;
        next = number - 1;
    }
    int index = next.Value;
    visited.Add(index);
    Header($"MODULE {index+1:00}: {modules[index].Title}");
    Console.WriteLine(modules[index].Body);
    if (index == 13) { Console.Write("Rating (optional): "); Console.ReadLine(); Console.WriteLine("Feedback acknowledged. No records retained."); }
    Console.WriteLine("\n[N] Next   [M] Menu   [Q] Exit");
    var action = Console.ReadLine()?.Trim().ToUpperInvariant();
    if (action is null or "Q") break;
    next = action == "N" && index+1 < modules.Length ? index+1 : null;
}
Header("End of Glimpse");
Console.WriteLine("Thank you for participating.\nFuture interactions are welcome but not required.\nNo compelling pretext necessary.\n\nApplication closed. Curiosity remains active.");

package aristutor

import (
	"fmt"
	"strings"
)

const (
	ExampleIliadWorkID    ID = "example-iliad"
	ExampleIliadEditionID ID = "example-iliad-bryant-standard-ebooks"
	ExampleIliadPacketID  ID = "example-iliad-book-1-opening-packet"
	ExampleIliadGuideID   ID = "example-iliad-book-1-opening-guide"
	ExampleIliadVersion      = "standard-ebooks-3d6eb94-book-1-opening-v1"
	ExampleIliadSourceURL    = "https://github.com/standardebooks/homer_the-iliad_william-cullen-bryant"
)

// EnsureExampleLibrary installs a small, usable Great Works example without
// requiring an administrator to publish content before opening the web app.
// The immutable IDs make this safe to call on every server start.
func (s Service) EnsureExampleLibrary() error {
	publication := exampleIliadPublication()
	works, err := s.Store.Works()
	if err != nil {
		return err
	}
	foundWork := false
	for _, work := range works {
		if work.ID == publication.Work.ID {
			foundWork = true
			break
		}
	}
	if !foundWork {
		if _, err := s.PublishWork(publication); err != nil {
			return fmt.Errorf("publish Iliad example: %w", err)
		}
	} else if _, err := s.Store.Edition(publication.Edition.ID); err != nil {
		return fmt.Errorf("Iliad example work exists without its immutable edition: %w", err)
	}

	packet := exampleIliadSourcePacket()
	if _, err := s.Store.SourcePacket(packet.ID); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "not found") {
			return err
		}
		if _, err := s.PublishSourcePacket(packet); err != nil {
			return fmt.Errorf("publish Iliad example source packet: %w", err)
		}
	}

	guides, err := s.Store.ReadingGuides()
	if err != nil {
		return err
	}
	guide := exampleIliadReadingGuide()
	for _, existing := range guides {
		if existing.ID == guide.ID && existing.Version == guide.Version {
			return nil
		}
	}
	if _, err := s.PublishReadingGuide(guide); err != nil {
		return fmt.Errorf("publish Iliad example reading guide: %w", err)
	}
	return nil
}

func exampleIliadPublication() WorkPublication {
	return WorkPublication{
		Work: Work{
			ID: ExampleIliadWorkID, Title: "The Iliad", Creator: "Homer · translated by William Cullen Bryant",
			Kind: "great_work", Description: "An epic poem about wrath, honor, leadership, loss, and the costs of war.",
			Subjects: []string{"epic poetry", "wrath", "honor", "leadership", "war"},
		},
		Edition: Edition{
			ID: ExampleIliadEditionID, WorkID: ExampleIliadWorkID,
			Title:            "The Iliad — William Cullen Bryant translation (Book I guided excerpt)",
			Language:         "en-US",
			PublicationLabel: "Standard Ebooks",
			Rights:           RightsPublicDomain,
			RightsNote:       "The upstream source text is believed to be in the United States public domain; Standard Ebooks contributors dedicate their contributions under CC0 1.0. This built-in edition is a guided excerpt from the opening of Book I.",
			SourceURL:        ExampleIliadSourceURL,
			Version:          ExampleIliadVersion,
		},
		Segments: []Segment{
			{
				ID: "example-iliad-book-1-p1", StableLocator: "book-1.p-1", Title: "The invocation", SpoilerLevel: 0,
				Body: `O Goddess! Sing the wrath of Peleus’ son,
Achilles; sing the deadly wrath that brought
Woes numberless upon the Greeks, and swept
To Hades many a valiant soul, and gave
Their limbs a prey to dogs and birds of air⁠—
For so had Jove appointed⁠—from the time
When the two chiefs, Atrides, king of men,
And great Achilles, parted first as foes.`,
			},
			{
				ID: "example-iliad-book-1-p2-3", StableLocator: "book-1.p-2-3", Title: "The priest’s appeal", SpoilerLevel: 1,
				Body: `Which of the gods put strife between the chiefs,
That they should thus contend? Latona’s son
And Jove’s. Incensed against the king, he bade
A deadly pestilence appear among
The army, and the men were perishing.
For Atreus’ son with insult had received
Chryses the priest, who to the Grecian fleet
Came to redeem his daughter, offering
Uncounted ransom. In his hand he bore
The fillets of Apollo, archer-god,
Upon the golden sceptre, and he sued
To all the Greeks, but chiefly to the sons
Of Atreus, the two leaders of the host:⁠—

“Ye sons of Atreus, and ye other chiefs,
Well-greaved Achaians, may the gods who dwell
Upon Olympus give you to o’erthrow
The city of Priam, and in safety reach
Your homes; but give me my beloved child,
And take her ransom, honoring him who sends
His arrows far, Apollo, son of Jove.”`,
			},
			{
				ID: "example-iliad-book-1-p4-5", StableLocator: "book-1.p-4-5", Title: "Agamemnon refuses", SpoilerLevel: 2,
				Body: `Then all the other Greeks, applauding, bade
Revere the priest and take the liberal gifts
He offered, but the counsel did not please
Atrides Agamemnon; he dismissed
The priest with scorn, and added threatening words:⁠—

“Old man, let me not find thee loitering here,
Beside the roomy ships, or coming back
Hereafter, lest the fillet thou dost bear
And sceptre of thy god protect thee not.
This maiden I release not till old age
Shall overtake her in my Argive home,
Far from her native country, where her hand
Shall throw the shuttle and shall dress my couch.
Go, chafe me not, if thou wouldst safely go.”`,
			},
		},
	}
}

func exampleIliadSourcePacket() SourcePacket {
	return SourcePacket{
		ID: ExampleIliadPacketID, EditionID: ExampleIliadEditionID,
		Title: "The Iliad, Book I: the conflict begins", Version: ExampleIliadVersion,
		Instructions:      "Read the opening in three bounded passes. Anchor notes to exact phrases and cite the stable paragraph locator in your interpretation.",
		CitationStyle:     "Standard Ebooks Book I paragraph locator",
		ClosedBook:        true,
		AllowedSegmentIDs: []ID{"example-iliad-book-1-p1", "example-iliad-book-1-p2-3", "example-iliad-book-1-p4-5"},
	}
}

func exampleIliadReadingGuide() ReadingGuide {
	return ReadingGuide{
		ID: ExampleIliadGuideID, Version: ExampleIliadVersion,
		Title:       "The Iliad: Wrath at the beginning",
		Description: "Read the opening of Book I closely, build an interpretation of authority and refusal, then reconstruct it later from memory.",
		WorkID:      ExampleIliadWorkID, EditionID: ExampleIliadEditionID, SourcePacketID: ExampleIliadPacketID,
		Themes: []string{"wrath", "honor", "leadership", "epic poetry"}, Difficulty: 1,
		Steps: []ReadingGuideStep{
			{ID: "iliad-before", Phase: ReadingBefore, Title: "Before reading", Prompt: "From the title and what you already know, predict what kind of conflict the poem will put at its center.", EstimatedMinutes: 2},
			{ID: "iliad-invocation", Phase: ReadingDuring, Title: "Name the poem’s problem", Prompt: "Read only the invocation. Mark the phrase that most clearly tells you what the poem thinks matters.", SegmentIDs: []ID{"example-iliad-book-1-p1"}, SpoilerCeiling: 0, AnnotationPrompts: []string{"Which phrase frames the cause or cost of the story?"}, RequiredAnnotations: 1, EstimatedMinutes: 4},
			{ID: "iliad-appeal", Phase: ReadingDuring, Title: "Hear the appeal", Prompt: "Read Chryses’ arrival and request. Revise your prediction about the conflict.", SegmentIDs: []ID{"example-iliad-book-1-p2-3"}, SpoilerCeiling: 1, AnnotationPrompts: []string{"What gives Chryses moral, religious, or political standing?"}, RequiredAnnotations: 1, EstimatedMinutes: 5},
			{ID: "iliad-refusal", Phase: ReadingDuring, Title: "Test authority", Prompt: "Read Agamemnon’s response. Identify the choice that turns authority into a larger danger.", SegmentIDs: []ID{"example-iliad-book-1-p4-5"}, SpoilerCeiling: 2, AnnotationPrompts: []string{"Where does Agamemnon’s language cross from command into abuse of power?"}, RequiredAnnotations: 1, EstimatedMinutes: 5},
			{ID: "iliad-after", Phase: ReadingAfter, Title: "Build an interpretation", Prompt: "Using your annotations and at least two paragraph locators, explain how the opening connects wrath, authority, and consequences.", EstimatedMinutes: 10, Assess: true},
			{ID: "iliad-delayed", Phase: ReadingDelayed, Title: "Reconstruct the opening", Prompt: "Without reopening the text or your notes, reconstruct the conflict and apply its pattern to a different leadership decision.", EstimatedMinutes: 10, DelayedHours: 48, Assess: true},
		},
		Rubric: StructuredRubric{
			ID: "example-iliad-interpretation-rubric", Version: "v1", Title: "Opening interpretation",
			Criteria: []RubricCriterion{{
				ID: "interpretation", Title: "Warranted interpretation",
				Description: "Makes a specific claim about wrath and authority, grounds it in the opening, and explains why the evidence matters.", Weight: 1,
				Levels: []RubricLevel{
					{Score: 0, Label: "Summary", Description: "Retells events without a supported interpretive claim."},
					{Score: 0.5, Label: "Emerging", Description: "Makes a relevant claim with partial or weakly explained support."},
					{Score: 1, Label: "Warranted", Description: "Makes a specific claim and explains how precise evidence supports it."},
				},
			}},
		},
	}
}

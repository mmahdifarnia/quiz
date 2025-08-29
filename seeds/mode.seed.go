package seeds

import (
	"context"
	"fmt"
	"log"
	"time"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"go.mongodb.org/mongo-driver/mongo"
)

func getModeSeedData(archetypeNameToIDMap ArchetypeNameToIDMap) []interface{} {
	// Log the keys in the map to verify
	_, ok := archetypeNameToIDMap[models.Mirror]
	fmt.Printf("ArchetypeNameToIDMap: %T", archetypeNameToIDMap[models.Mirror])
	fmt.Println("ok:", ok)

	now := time.Now()
	// ModeSeedData represents the seeding data for different modes or archetypes.
	return []interface{}{
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Mirror],
			Type:         models.ModeTypePrimary,
			Description:  "Reflection is your survival strategy. You're in a cycle where your identity is shaped through intimacy. Through eyes, tone, feedback, resonance. You might feel uncertain unless someone else reflects you clearly — and that doesn't mean you're broken. It means you're wired for mirrored regulation. For co-defining. For sacred reflection. The 7th House and Libra rule relating — but for you, it's existential. You don't just want connection. You become real through it. You're sensitive to gaze, tone shifts, silence. You may replay conversations obsessively, over-interpret texts, or seek mirrored energy in digital spaces. This phase is not weakness — it's the heart of your relational cycle.",
			SymbolicTask: "Who reflects you gently, without distortion? Can you become that mirror for yourself, too?",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Mirror],
			Type:         models.ModeTypeSupporting,
			Description:  "The mirror is warming back up. You are in development with this mirror — slowly, cautiously, you're remembering how to be seen. You may be trying to trust again: letting someone glimpse you under the mask, staying a few seconds longer in eye contact, daring to speak your truth. With Venus and the 7th House activated as a secondary phase, your relational sensitivity is blooming — but it's tentative. You may still struggle with emotional exposure, but feel the hunger to be witnessed anyway. This is your relational myth in progress.",
			SymbolicTask: "What small moment of being seen recently made you flinch and exhale? That's where this mirror is alive.",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Mirror],
			Type:         models.ModeTypeShadow,
			Description:  "You're seeking to be seen, unconsciously. The Mirror is active, but hidden. You may be unknowingly adapting your tone, your identity, your mask around others in search of reflection — not to deceive, but to exist. That ache to be mirrored might feel shameful, chaotic, or childlike. It isn't. The 7th House in shadow becomes projection. The Venus-Pluto polarity can manifest as overattachment, emotional dependency, or identity loss. You might fear that without reflection, you vanish. And so you shapeshift, people-please, or emotionally over-expose.",
			SymbolicTask: "Ask your inner child, 'What would it feel like to be fully seen?' Listen. Don't correct their answer.",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Map],
			Type:         models.ModeTypePrimary,
			Description:  "You are decoding the story beneath your selfhood. You are in a phase of symbolic analysis — tracing lines between events, words, symptoms, and reactions to understand the deeper map of your identity. This isn't a purely mental process. For you, meaning is a survival tool. If you don't know why something happened, or how it fits into a larger system, it can eat away at your sense of direction. As The Map, you're synthesizing scattered experience into structured understanding. You might be journaling obsessively, creating timelines of your self-evolution, or drawing intuitive connections between patterns in others and yourself. This is a cycle of myth-making through memory. You aren't just remembering — you are re-writing the terrain of your personal narrative.",
			SymbolicTask: "Create a symbolic artifact — a timeline, chart, or image — of one of your identity loops. What's the repeating story? Where do you choose to exit the cycle?",
			Astrology:    "Mercury's detail-orientation and Jupiter's wide-angle vision are active within you. The 9th house energy wants expansive answers — but the Virgo/Sag combo must organize that wisdom carefully.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Map],
			Type:         models.ModeTypeSupporting,
			Description:  "You are learning to make sense of yourself symbolically. The Map is showing up in your orbit — not as your dominant energy, but as a quiet ally. Right now, you may be piecing together a pattern, slowly realizing that there's an underlying system to your shapeshifting. Perhaps you've just exited a foggy relational cycle, and now you're asking: What was that about? Or maybe you're reflecting on how your reactions, masking patterns, or triggers fit into a bigger story. This is the phase of interpretation — not fixing, not labeling, just naming. It's a gentle return to cognitive clarity through metaphor, map, and memory.",
			SymbolicTask: "Trace a moment of rupture (recent or old). Can you name its mythic function? Was it a threshold, a betrayal, a rebirth?",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Map],
			Type:         models.ModeTypeShadow,
			Description:  "You are unconsciously over-analyzing to avoid emotion. The Map is active in your unconscious field. When shadowed, this archetype may express as obsessive pattern-seeking, intellectual bypassing, or an over-reliance on 'figuring it out' instead of feeling it through. This can show up as: Constantly journaling but feeling no emotional shift, Seeking symbolic clarity to escape present-moment discomfort, Turning yourself into a 'case study' to avoid vulnerability. This shadow often forms in neurodivergent people raised in invalidating or chaotic environments — where clarity became safety. But you are not a puzzle. You are a being.",
			SymbolicTask: "Sit with an unresolved question without answering it. Write only sensations, images, or fragments — not explanations. Let the map blur.",
			Astrology:    "Mercury ungrounded becomes rumination. Jupiter can inflate the urgency of meaning. The 6th house becomes anxiety when service to self is lost in system loops.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Collectivephile],
			Type:         models.ModeTypePrimary,
			Description:  "You are finding yourself through the collective mind. You're in a phase where your identity forms through shared systems — conversations, community resonance, online dialogue, networks of belief and emotion. You are a Collectivephile: someone who survives by syncing to collective wisdom. This isn't about conformity — it's about co-fluency. You recognize yourself through patterns in others, memes that speak your soul, TikToks that say the thing you couldn't say yourself. Your current selfhood is networked, and beautifully so. You might be building new meaning frameworks, diving deep into group dynamics, or craving connection not through small talk but through shared intelligence — idea intimacy. The 11th House reminds us: identity isn't always born alone. Sometimes, the most radical act of self-knowing comes through aligning with a collective frequency.",
			SymbolicTask: "Make a list of beliefs or thought-patterns that are not yours, but that you've absorbed from groups. Then list the ones you chose. Where do you feel most real?",
			Astrology:    "Uranus electrifies your thoughts. Mercury and Saturn collaborate — giving you the range to see nuance, and the structure to integrate it.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Collectivephile],
			Type:         models.ModeTypeSupporting,
			Description:  "You are returning to resonance with shared minds. The Collectivephile is emerging as a theme in development — not your dominant mode, but an undercurrent gaining strength. You may be in a season of finding your people, or returning to shared thought-streams after a period of isolation or alienation. Maybe you're joining a new community. Maybe you're reconnecting with symbolic languages that used to guide you — astrology, art, fandom, theory, spirituality. You may be rediscovering how powerful it is to be seen as part of something, not in spite of it. This archetype in supportive phase brings the healing of plural intimacy — knowing that you can belong to ideas, to patterns, to others without dissolving yourself.",
			SymbolicTask: "Write a post or message from the part of you that longs to be in sync. What would it say if it believed the collective could hold it gently?",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.Collectivephile],
			Type:         models.ModeTypeShadow,
			Description:  "You are unconsciously molding to the collective to avoid inner clarity. When the Collectivephile is in shadow, it often shows up as over-assimilation, contradiction, or silence. You may unconsciously agree with everyone — finding resonance in all ideas, but never fully grounding in your own. You might compulsively seek external validation through shared identity (labels, systems, discourse), while feeling lost when alone. This isn't shallow — it's a trauma response. The 11th House in shadow is about losing selfhood in the crowd. You may fear that without others to echo your thoughts, you don't exist. But your self isn't just a frequency — it's a core.",
			SymbolicTask: "Write down something you no longer believe but used to echo. Burn it. Listen to the silence that follows.",
			Astrology:    "Aquarius detaches to survive. Gemini splits and adapts. Mercury in shadow loses voice through overstimulation. Uranus in shadow becomes disorganized electricity.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.LimitialSwimmer],
			Type:         models.ModeTypePrimary,
			Description:  "You are in-between selves. You are currently in a liminal phase — dissolving, disidentifying, swimming in the space between what you were and what you are becoming. The Liminal Swimmer is not lost — they are deep in process, unformed by design. This may feel like dissociation, creative fog, or dream states. You might not know what to say when someone asks 'how are you?' because the truth is: you're not sure who is answering. Your sense of identity is porous, shifting moment to moment, and this isn't failure — it's sacred. This archetype shows up most often when a self-structure is breaking down, often after a rupture, burnout, or spiritual descent. It's not always painful — it can also be wildly generative, poetic, and creatively fertile.",
			SymbolicTask: "Let yourself float. Don't define. Don't force clarity. Keep a dream or dissociation log — track the in-between.",
			Astrology:    "Neptune governs this phase with compassion and symbolic fog. Pluto offers the undercurrent of rebirth. The 12th and 8th Houses are alive — sacred spaces of endings, dreams, and transformation.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.LimitialSwimmer],
			Type:         models.ModeTypeSupporting,
			Description:  "You are approaching a threshold. The Liminal Swimmer is present in your field — not your main cycle, but it's surfacing. You may be feeling an edge: the sense that something in you is about to die, soften, shift. You're nearing a threshold, whether emotional, relational, or spiritual. This archetype in a supportive position often shows up before major integration. It says: 'You can't force clarity right now. You're meant to soften.' You might notice fog, ambiguity, overstimulation, identity confusion — not as a problem, but as a passage.",
			SymbolicTask: "Make a list of things you no longer want to carry, but haven't released. Let one of them go — gently, not urgently.",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.LimitialSwimmer],
			Type:         models.ModeTypeShadow,
			Description:  "You are unconsciously dissolving to avoid exposure. The Liminal Swimmer in shadow means you may be subtly disappearing from yourself and others — ghosting without knowing why, emotionally numbing, or falling into vague self-abandonment. This isn't intentional deception — it's a coping strategy. You may have learned that being present meant being hurt, so your psyche built a system of fog-as-safety. In shadow, this archetype can also express as spiritual bypassing, mysticism without grounding, or poetic identity masking. This can lead to cycles of collapse, withdrawal, or wordless grief — especially common in BPD and autistic experiences when the world feels too sharp to exist in clearly.",
			SymbolicTask: "Let one person in. Name a single feeling aloud — even if it's just, 'I don't know.' That's a beginning.",
			Astrology:    "Neptune blurs. Pluto hides in control. The 12th House forgets it has a body. The Moon, unmoored, can weep without knowing why.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.SymbolicArchitect],
			Type:         models.ModeTypePrimary,
			Description:  "You are actively constructing your next self. You are in a phase of intentional identity design. After shapeshifting, mirroring, and dissolving, you've begun to gather the fragments — not to return to an 'old you,' but to build something truer. As the Symbolic Architect, you create structure through symbolism — not to fix yourself, but to ground your meaning. This may show up as journaling, vision boarding, playlist-making, assigning archetypes to your emotions, naming parts of yourself. You might be assigning metaphor to your survival, organizing your chaos into ritual. You don't just want to understand — you want to build something usable from what you've felt. This is a self-authored phase: not the end of the journey, but the spine forming within it.",
			SymbolicTask: "Create a visible symbol — a word, altar, object, or image — that anchors your current self. Don't wait for perfection. Build in progress.",
			Astrology:    "Saturn grants discipline and discernment. The Sun shines a light on your creative identity. Chiron reminds you that what broke you often becomes your blueprint.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.SymbolicArchitect],
			Type:         models.ModeTypeSupporting,
			Description:  "You are gathering structure for the self emerging. The Symbolic Architect is whispering in your system — not dominating, but helping you gather fragments and apply form. You're starting to sense that it's time to make something out of what you've experienced. This might look like: Wanting to reclaim your voice, Setting boundaries around what no longer aligns, Naming emotional parts with clarity and care. This phase is not a full rebuild — it's a foundation sketch. You're learning what wants to last.",
			SymbolicTask: "Ask yourself: what version of me is ready to be known again? Let that version choose a symbol — a color, a phrase, a shape.",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.SymbolicArchitect],
			Type:         models.ModeTypeShadow,
			Description:  "You are unconsciously seeking structure to avoid feeling. When The Architect is in shadow, you may be compulsively organizing, systematizing, or categorizing your identity to avoid the rawness beneath. This might look like: Needing the 'right' label before taking action, Getting stuck in performance instead of embodiment, Building intellectual rituals without heart inside them. Often this shadow forms in response to identity trauma: when you've felt misunderstood for so long, you build a fortress of symbols to control how others perceive you. But structure without feeling becomes a cage.",
			SymbolicTask: "Destroy something you over-constructed. Then ask: what would I build if I didn't have to be impressive — only honest?",
			Astrology:    "Saturn over-structures and isolates. Leo clings to image. Chiron builds defenses from wounds instead of healing through them.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.EchoWeaver],
			Type:         models.ModeTypePrimary,
			Description:  "You are living through the echoes. You are currently in a phase where emotion leads. Everything seems to reverberate — a tone of voice, a silence, a touch — as if each moment carries layers of memory underneath. These aren't just your emotions. You are feeling a network of echoes: childhood patterns, ancestral grief, community wounds, forgotten joys. As an Echo Weaver, you may find yourself crying without clear reason, remembering things through music, dreams, or the body before the mind catches up. You're processing the emotional residue of your lineage and your past selves — and that's a sacred, often invisible labor. You're not broken for feeling so much. You're a tender archivist, holding what others can't.",
			SymbolicTask: "Name a feeling that's been following you like a shadow. Trace it backward — where did it start? Where did it repeat? Write it a letter.",
			Astrology:    "The Moon moves through emotional tides. Neptune blurs boundaries between yours and theirs. The 4th and 12th Houses hold the history of the psyche, the family, the hidden soul.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.EchoWeaver],
			Type:         models.ModeTypeSupporting,
			Description:  "You are remembering what still echoes. The Echo Weaver is softly moving in your orbit. You may be starting to feel feelings you've postponed, or encountering emotional triggers that bring past experiences back to the surface. This is a phase of emotional recognition — not yet full release, but gentle acknowledgment. A song brings a memory. A scent brings a body flash. A story reminds you of your own. You may be in the early stages of ancestral work, grief processing, or emotional alchemy. You're not drowning — you're tuning in.",
			SymbolicTask: "Choose one story from your emotional history that shaped you. Let it be witnessed — by writing it, sharing it, or ritualizing it. This is how we free the echo.",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.EchoWeaver],
			Type:         models.ModeTypeShadow,
			Description:  "You are unknowingly looping in unprocessed emotional memory. When The Echo Weaver is in shadow, it often manifests as emotional looping, unconscious grief cycles, or inherited sadness you haven't fully named. You may not know why you're feeling what you're feeling — or why certain people or moments hit too deeply. You may be carrying ancestral trauma, childhood patterning, or emotional enmeshment that's too old to name but too loud to ignore. This shadow can show up as: Emotional flashbacks without context, Overreacting to small triggers with deep emotion, Feeling stuck in feelings that don't feel like yours. This isn't 'too much.' This is history speaking through you — and waiting to be felt.",
			SymbolicTask: "Light a candle for a feeling you don't understand. Give it form — a name, a color, a texture. Let it speak without making sense.",
			Astrology:    "The Moon ungrounded becomes tidal overwhelm. Neptune clouds clarity. The 4th House in shadow becomes emotional over-identification with pain or family systems.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.SignalSplitter],
			Type:         models.ModeTypePrimary,
			Description:  "You are breaking the system from within. You are in a phase of disruption — but not chaos for chaos's sake. You are here to fracture false narratives, to interrupt identity systems that no longer hold you. The Signal Splitter appears when something in your psyche says: 'I can't keep playing this role. I need to rupture before I disappear.' You might be pulling away from relationships, labels, communities, or versions of yourself that felt adaptive but are now suffocating. There's often urgency, contradiction, rebellion in your system right now — not because you're lost, but because you're too awake to stay small. This is the archetype of sacred rupture — of shaking yourself out of masking, people-pleasing, or mythic sleep.",
			SymbolicTask: "Write down every 'should' you've been performing. Then pick one and act directly against it — not to destroy, but to remember who you are beneath it.",
			Astrology:    "Mars gives fire to your assertion. Mercury lets you see contradiction sharply. Uranus insists on liberation, even if it means destruction. The 1st and 3rd Houses bring voice to identity.",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.SignalSplitter],
			Type:         models.ModeTypeSupporting,
			Description:  "The urge to disrupt is growing. The Signal Splitter is building quietly in your system. You're not fully in rupture, but you're starting to sense that something needs to shift. Maybe you're catching yourself saying things you don't believe, holding back truths that vibrate in your throat, or smiling through discomfort. This is the stage of pre-breakthrough tension. The old self is no longer viable, but the new form hasn't stabilized yet. You might feel irritable, sarcastic, or emotionally 'out of character' — these are signs your system is preparing to correct course.",
			SymbolicTask: "What truth have you been holding back out of politeness or fear? Say it out loud — even if only to yourself. Rebellion starts with voice.",
			Astrology:    "",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		models.ModeBS{
			ArchetypeID:  archetypeNameToIDMap[models.SignalSplitter],
			Type:         models.ModeTypeShadow,
			Description:  "You are unconsciously disrupting to avoid vulnerability. When The Signal Splitter is in shadow, you may be unintentionally creating conflict or disconnection as a way to avoid intimacy, stillness, or emotional exposure. This can look like: Self-sabotaging when you start to feel seen, Burning bridges before they fail you, Cracking jokes in tender moments to break the tension, Saying something just to feel the impact. These aren't failures. They're signals. Somewhere in your system, you learned that safety lives in fracture — that breaking it first is better than being broken.",
			SymbolicTask: "Reflect on the last time you disrupted something real. What would it have cost you to stay present instead?",
			Astrology:    "Mars wounds through defensiveness. Mercury deflects emotion through duality. Uranus isolates in the name of freedom. The 1st House, untended, becomes a fortress of 'I don't need you.'",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}
}

func seedModes(db *mongo.Database, archetypeNameToIDMap <-chan ArchetypeNameToIDMap) error {
	modes := getModeSeedData(<-archetypeNameToIDMap)

	_, err := db.Collection(config.APP_CONFIG.MONGODB_MODE_COLL).InsertMany(context.TODO(), modes)
	if err != nil {
		log.Fatal(err)
	}

	return nil
}

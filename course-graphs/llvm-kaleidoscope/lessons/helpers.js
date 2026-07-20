'use strict';

const mc = (slug, prompt, choices, correctAnswer, rubric) => ({
  slug,
  type: 'multiple_choice',
  prompt,
  choices: choices.map(([id, text]) => ({ id, text })),
  correct_answer: correctAnswer,
  rubric,
});

const written = (slug, prompt, rubric, sampleAnswer) => ({
  slug,
  type: 'written',
  prompt,
  rubric,
  sample_answer: sampleAnswer,
});

const prerequisite = (id, label) => ({ id, label });

const source = (sourceAnchor, sourceAtom, learnerAction, sourceRole = 'direct') => ({
  source_anchor: sourceAnchor,
  source_atom: sourceAtom,
  learner_action: learnerAction,
  disposition: 'teach',
  source_role: sourceRole,
});

module.exports = { mc, written, prerequisite, source };

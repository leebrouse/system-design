(() => {
  const quizzes = document.querySelectorAll("[data-quiz]");

  quizzes.forEach((quiz) => {
    const options = Array.from(quiz.querySelectorAll("[data-choice]"));
    const feedback = quiz.querySelector(".quiz-feedback");
    const correctChoice = quiz.dataset.correct;
    const correctExplanation =
      quiz.dataset.explanation || "回答正确，可以继续。";

    options.forEach((option) => {
      option.setAttribute("aria-pressed", "false");
      option.addEventListener("click", () => {
        if (quiz.dataset.answered === "true") {
          return;
        }

        const isCorrect = option.dataset.choice === correctChoice;
        option.dataset.state = isCorrect ? "correct" : "wrong";
        option.setAttribute("aria-pressed", String(isCorrect));

        if (!isCorrect) {
          feedback.dataset.tone = "wrong";
          feedback.textContent =
            option.dataset.feedback || "这个选择还需要再检查一次。";
          return;
        }

        quiz.dataset.answered = "true";
        feedback.dataset.tone = "correct";
        feedback.textContent = correctExplanation;

        options.forEach((answer) => {
          answer.disabled = true;
          if (answer.dataset.choice === correctChoice) {
            answer.dataset.state = "correct";
          }
        });
      });
    });
  });
})();


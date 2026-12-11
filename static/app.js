// Отметки «урок пройден» хранятся в localStorage, фильтр уроков в боковом меню.
(function () {
  const KEY = "go-course-done";
  const done = new Set(JSON.parse(localStorage.getItem(KEY) || "[]"));
  const save = () => localStorage.setItem(KEY, JSON.stringify([...done]));

  function paint() {
    const links = document.querySelectorAll(".sidebar a[data-url]");
    let n = 0;
    links.forEach((a) => {
      const ok = done.has(a.dataset.url);
      a.classList.toggle("is-done", ok);
      if (ok) n++;
    });
    const p = document.getElementById("progress");
    if (p) p.textContent = `Пройдено: ${n} из ${links.length}`;
  }

  const box = document.getElementById("done");
  if (box) {
    box.checked = done.has(box.dataset.url);
    box.addEventListener("change", () => {
      box.checked ? done.add(box.dataset.url) : done.delete(box.dataset.url);
      save();
      paint();
    });
  }
  paint();

  const filter = document.getElementById("filter");
  filter.addEventListener("input", () => {
    const q = filter.value.trim().toLowerCase();
    document.querySelectorAll(".sidebar .module").forEach((m) => {
      let any = false;
      m.querySelectorAll("li").forEach((li) => {
        const hit = !q || li.textContent.toLowerCase().includes(q);
        li.hidden = !hit;
        any = any || hit;
      });
      const titleHit = m.querySelector(".module-title").textContent.toLowerCase().includes(q);
      m.hidden = q && !any && !titleHit;
      m.classList.toggle("filtering", !!q);
    });
  });

  // Тесты после уроков: проверка ответа, пояснение, итог. Если все ответы
  // верные, урок отмечается пройденным.
  const QKEY = "go-course-quiz";
  const results = JSON.parse(localStorage.getItem(QKEY) || "{}");
  document.querySelectorAll(".quiz").forEach((quiz, qzi) => {
    const qs = [...quiz.querySelectorAll(".q")];
    const page = (box && box.dataset.url) || location.pathname;
    const key = page + "#" + qzi;
    const answered = new Map();
    const score = quiz.querySelector(".quiz-score");
    const showScore = () => {
      if (answered.size < qs.length) return;
      const ok = [...answered.values()].filter(Boolean).length;
      score.textContent = ok === qs.length
        ? `Все ответы верны (${ok} из ${qs.length}), урок отмечен пройденным.`
        : `Верно ${ok} из ${qs.length}. Перечитайте разделы с ошибками и попробуйте ещё раз.`;
      score.className = "quiz-score " + (ok === qs.length ? "good" : "bad");
      results[key] = { ok, total: qs.length };
      localStorage.setItem(QKEY, JSON.stringify(results));
      if (ok === qs.length && box) {
        done.add(box.dataset.url);
        box.checked = true;
        save();
        paint();
      }
    };
    if (results[key]) {
      score.textContent = `Прошлый результат: ${results[key].ok} из ${results[key].total}.`;
    }
    qs.forEach((q, i) => {
      const correct = q.dataset.correct.split(",").map(Number);
      const inputs = [...q.querySelectorAll("input")];
      const btn = q.querySelector(".q-check");
      const res = q.querySelector(".q-result");
      btn.addEventListener("click", () => {
        if (btn.dataset.state === "done") {
          inputs.forEach((inp) => { inp.checked = false; inp.disabled = false; inp.parentElement.classList.remove("right", "wrong"); });
          res.textContent = "";
          q.querySelector(".q-explain")?.setAttribute("hidden", "");
          btn.textContent = "Проверить";
          btn.dataset.state = "";
          answered.delete(i);
          return;
        }
        const chosen = inputs.filter((x) => x.checked).map((x) => Number(x.value));
        if (!chosen.length) { res.textContent = "Выберите ответ"; return; }
        const ok = chosen.length === correct.length && chosen.every((c) => correct.includes(c));
        inputs.forEach((inp) => {
          const v = Number(inp.value);
          inp.disabled = true;
          if (correct.includes(v)) inp.parentElement.classList.add("right");
          else if (inp.checked) inp.parentElement.classList.add("wrong");
        });
        res.textContent = ok ? "Верно" : "Неверно";
        res.className = "q-result " + (ok ? "good" : "bad");
        q.querySelector(".q-explain")?.removeAttribute("hidden");
        btn.textContent = "Ещё раз";
        btn.dataset.state = "done";
        answered.set(i, ok);
        showScore();
      });
    });
  });

  // Статус упражнений: файл .cache/progress.json пишет `go run ./cmd/check`,
  // а локальный сервер курса отдаёт его по адресу /progress.json.
  const exs = document.querySelectorAll(".exercise[data-ex]");
  if (exs.length) {
    fetch("/progress.json").then((r) => (r.ok ? r.json() : null)).then((p) => {
      if (!p || !p.exercises) return;
      const label = { pass: "решено ✓", fail: "есть ошибки", todo: "не начато" };
      exs.forEach((ex) => {
        const st = p.exercises[ex.dataset.ex];
        const el = ex.querySelector(".ex-status");
        if (st && el) { el.textContent = label[st] || st; el.className = "ex-status " + st; }
      });
    }).catch(() => {});
  }

  // Кнопка «Копировать» у блоков кода.
  document.querySelectorAll("article pre").forEach((pre) => {
    const b = document.createElement("button");
    b.className = "copy";
    b.textContent = "Копировать";
    b.onclick = () => {
      navigator.clipboard.writeText(pre.innerText.replace(/Копировать$/, "")).then(() => {
        b.textContent = "Скопировано";
        setTimeout(() => (b.textContent = "Копировать"), 1200);
      });
    };
    pre.appendChild(b);
  });
})();

import './style.css'
import { Add, List, Delete, Toggle } from '../wailsjs/go/backend/TaskService.js'

document.addEventListener("DOMContentLoaded", async () => {
    const input = document.getElementById("taskInput");
    const addBtn = document.getElementById("addBtn");
    const list = document.getElementById("taskList");
    const errorMsg = document.getElementById("error");
    //Переключение режима светлый/темный
    const themeBtn = document.getElementById("toggleTheme");
    themeBtn.addEventListener("click", () => {
        document.body.classList.toggle("dark");
        themeBtn.textContent = document.body.classList.contains("dark") ? "☀️" : "🌙";
    });
    //Фильтрация по статусу
    let currentFilter = "all";

    document.getElementById("filterAll").onclick = () => { currentFilter = "all"; renderTasks(); };
    document.getElementById("filterActive").onclick = () => { currentFilter = "active"; renderTasks(); };
    document.getElementById("filterDone").onclick = () => { currentFilter = "done"; renderTasks(); };

    //Отоброжения задач
    async function renderTasks() {
        let tasks = await List();
        if (currentFilter === "active") tasks = tasks.filter(t => !t.done);
        if (currentFilter === "done") tasks = tasks.filter(t => t.done);
        list.innerHTML = "";
        tasks.sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt)); //Сортировка по дате обновления

        //Отметки задач как выполненные и удаление задач и зачеркивания текста выполненных задач
        tasks.forEach(t => {
            const li = document.createElement("li");
            //Использование розового цвета для обозначения выполненных задач
            li.innerHTML = `
                <span style="color:${t.done ? "pink" : "black"}; text-decoration:${t.done ? "line-through" : "none"}">
          ${t.text}
        </span>
                <button data-id="${t.id}" class="toggle">${t.done ? "↩" : "✔"}</button>
                <button data-id="${t.id}" class="delete">✖</button>
            `;
            list.appendChild(li);
        });
    }

    //Ввод и добавление новой задачи
    addBtn.addEventListener("click", async () => {
        const text = input.value.trim();
        if (!text) {
            errorMsg.textContent = "Enter the text of the task!";
            errorMsg.style.display = "block";
            return;
        }
        errorMsg.style.display = "none";
        await Add(text);
        input.value = "";
        await renderTasks();
    });

    list.addEventListener("click", async (e) => {
        if (e.target.classList.contains("delete")) {
            await Delete(e.target.dataset.id);
            await renderTasks();
        }
        if (e.target.classList.contains("toggle")) {
            await Toggle(e.target.dataset.id);
            await renderTasks();
        }
    });

    await renderTasks();
});

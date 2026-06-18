const API_URL = "http://localhost:8080/users";

const usersList = document.getElementById("usersList");
const userForm = document.getElementById("userForm");
const nameInput = document.getElementById("nameInput");
const emailInput = document.getElementById("emailInput");

async function loadUsers() {
  const response = await fetch(API_URL);
  const users = await response.json();

  usersList.innerHTML = "";

  users.forEach((user) => {
    const userCard = document.createElement("div");
    userCard.className = "user-card";

    userCard.innerHTML = `
      <strong>${user.name}</strong>
      <p>${user.email}</p>
      <div class="user-actions">
        <button onclick="editUser(${user.id}, '${user.name}', '${user.email}')">Изменить</button>
        <button onclick="deleteUser(${user.id})">Удалить</button>
      </div>
    `;

    usersList.appendChild(userCard);
  });
}

userForm.addEventListener("submit", async function (event) {
  event.preventDefault();

  const newUser = {
    name: nameInput.value,
    email: emailInput.value,
  };

  await fetch(API_URL, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(newUser),
  });

  nameInput.value = "";
  emailInput.value = "";

  loadUsers();
});

async function editUser(id, oldName, oldEmail) {
  const newName = prompt("Введите новое имя:", oldName);
  const newEmail = prompt("Введите новый email:", oldEmail);

  if (newName === null || newEmail === null) {
    return;
  }

  const updatedUser = {
    name: newName,
    email: newEmail,
  };

  await fetch(`${API_URL}/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(updatedUser),
  });

  loadUsers();
}

async function deleteUser(id) {
  await fetch(`${API_URL}/${id}`, {
    method: "DELETE",
  });

  loadUsers();
}

loadUsers();
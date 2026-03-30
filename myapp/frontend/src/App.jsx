import { useState, useEffect } from "react";
import logo from "./assets/images/logo-universal.png";
import "./App.css";
import { Greet } from "../wailsjs/go/main/App";
import { EventsOn, EventsOff } from "../wailsjs/runtime/runtime";

import { AnsiHtml } from "fancy-ansi/react";

export const ExampleComponent = ({ text }) => {
  return <AnsiHtml className="font-mono whitespace-pre text-sm" text={text} />;
};

function App() {
  const [resultText, setResultText] = useState(
    "Please enter your name below 👇",
  );
  const [name, setName] = useState("");
  const [currentTime, setCurrentTime] = useState("");
  const updateName = (e) => setName(e.target.value);
  const updateResultText = (result) => setResultText(result);

  // ここがキモ
  useEffect(() => {
    EventsOn("current_time", (msg) => {
      setCurrentTime(msg);
    });

    return () => {
      EventsOff("current_time");
      console.log("unmounting...");
    };
  });

  function greet() {
    Greet(name).then(updateResultText);
  }

  return (
    <div id="App">
      <img src={logo} id="logo" alt="logo" />
      <div id="result" className="result">
        {currentTime}
      </div>
      <div id="result" className="result">
        {resultText}
      </div>
      <div id="input" className="input-box">
        <input
          id="name"
          className="input"
          onChange={updateName}
          autoComplete="off"
          name="input"
          type="text"
        />
        <button className="btn" onClick={greet}>
          Greet
        </button>
      </div>
      <ExampleComponent text={currentTime} />
    </div>
  );
}

export default App;

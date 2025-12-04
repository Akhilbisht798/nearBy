import { Maps } from "./components/maps/maps"
import { socket } from "./socket/socket"

function App() {
  console.log(socket)
  return (
    <>
      <Maps position={[19.0760, 72.8777]}/>
    </>
  )
}

export default App

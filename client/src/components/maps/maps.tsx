import { MapContainer, TileLayer, Marker, Popup, useMapEvents, useMap } from 'react-leaflet'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import icon from 'leaflet/dist/images/marker-icon.png'
import iconShadow from 'leaflet/dist/images/marker-shadow.png'
import { useEffect, useState } from 'react';

const DefaultIcon = L.icon({
  iconUrl: icon,
  shadowUrl: iconShadow,
  iconSize: [25, 41],
  iconAnchor: [12, 41],
  popupAnchor: [1, -34],
  shadowSize: [41, 41]
});

const UserIcon = L.icon({
  iconUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon-2x.png',
  iconSize: [25, 41],
  iconAnchor: [12, 41],
  popupAnchor: [1, -34],
});


L.Marker.prototype.options.icon = DefaultIcon

function useUserLocation() {
  const [position, setPosition] = useState<[number, number] | null>(null);
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!navigator.geolocation) {
      setError("Geolocation is not support in your browser")
      return;
    }
    const watchId = navigator.geolocation.watchPosition(
      (position) => {
        const { latitude, longitude } = position.coords;
        setPosition([latitude, longitude]);
        setError(null);
      },
      (error) => {
        setError(`Geolocation Error: ${error.message}`)
        console.log(`Geolocation Error: ${error.message}`)
      },
      {
        enableHighAccuracy: true,
        timeout: 10000, 
        maximumAge: 60000,
      }
    );
    return () => navigator.geolocation.clearWatch(watchId);
  }, [])

  return { position, error };
}

interface MapClickHandlerProps {
  onSetClickMarker: (position: [number, number]) => void;
}

function MapClickHandler({ onSetClickMarker }: MapClickHandlerProps) {
  useMapEvents({
    click(e) {
      const { lat, lng } = e.latlng;
      console.log('Clicked:', { lat, lng });
      onSetClickMarker([lat, lng]);
    },
  });
  return null;
}

function ChangeMapView({ center }: { center: [number, number] }) {
  const map = useMap();
  
  useEffect(() => {
    if (center) {
      map.setView(center, map.getZoom());
    }
  }, [center, map]);
  
  return null;
}

interface MapsProps {
  position?: number[],
}

export const Maps: React.FC<MapsProps> = (_props) => {
  const [clickMarker, setClickMarker] = useState<[number, number] | null>(null);
  const { position, error }= useUserLocation();

  const center = position || [51.505, -0.09];
  console.log("you are right now: ", center);

  return (
    <MapContainer
      center={[center[0], center[1]]}
      zoom={13}
      scrollWheelZoom={false}
      style={{ height: '100vh', width: '100%' }}
    >
      <TileLayer
      attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
      url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
      />
      { position && <ChangeMapView center={position} />}
      { position && (
        <Marker
          position={position}
          icon={UserIcon}
        >
          <Popup>You are Here</Popup>
        </Marker>
      )
      }
      <MapClickHandler onSetClickMarker={setClickMarker} />
      {clickMarker && (
        <Marker position={clickMarker}>
          <Popup>
            You clicked here!
          </Popup>
        </Marker>
      )}
    </MapContainer>
  )
}

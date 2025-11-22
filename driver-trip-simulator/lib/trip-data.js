/**
 * Trip Data Module
 * Contains four predefined trip routes with GPS points and metadata
 * Data sourced from actual GPS pings in the database
 * Timestamps adjusted for realistic driving speeds (50-100 km/h)
 */

/**
 * Predefined trip routes
 * Each trip has template timestamps that will be adjusted at runtime
 */
export const TRIPS = [
  {
    "id": 1,
    "name": "Connecticut to Pennsylvania Cross-State",
    "description": "Long-distance route from Connecticut through New York to Pennsylvania",
    "daysAgo": 1,
    "startLocation": "Hartford, CT",
    "endLocation": "Eastern Pennsylvania",
    "gpsPoints": [
      {
        "latitude": 41.887777,
        "longitude": -72.308611,
        "timestamp": "2024-01-01T09:49:23.000Z"
      },
      {
        "latitude": 41.854722,
        "longitude": -72.383611,
        "timestamp": "2024-01-01T09:55:34.122Z"
      },
      {
        "latitude": 41.828888,
        "longitude": -72.478055,
        "timestamp": "2024-01-01T10:02:42.745Z"
      },
      {
        "latitude": 41.7875,
        "longitude": -72.565277,
        "timestamp": "2024-01-01T10:10:03.475Z"
      },
      {
        "latitude": 41.768333,
        "longitude": -72.658333,
        "timestamp": "2024-01-01T10:16:55.175Z"
      },
      {
        "latitude": 41.75,
        "longitude": -72.722777,
        "timestamp": "2024-01-01T10:21:49.392Z"
      },
      {
        "latitude": 41.721666,
        "longitude": -72.793333,
        "timestamp": "2024-01-01T10:27:31.308Z"
      },
      {
        "latitude": 41.666111,
        "longitude": -72.846111,
        "timestamp": "2024-01-01T10:34:00.823Z"
      },
      {
        "latitude": 41.601944,
        "longitude": -72.9025,
        "timestamp": "2024-01-01T10:41:19.839Z"
      },
      {
        "latitude": 41.544166,
        "longitude": -72.943055,
        "timestamp": "2024-01-01T10:47:33.031Z"
      },
      {
        "latitude": 41.544722,
        "longitude": -73.025833,
        "timestamp": "2024-01-01T10:53:27.337Z"
      },
      {
        "latitude": 41.51,
        "longitude": -73.046944,
        "timestamp": "2024-01-01T10:57:05.499Z"
      },
      {
        "latitude": 41.446666,
        "longitude": -73.0675,
        "timestamp": "2024-01-01T11:03:18.234Z"
      },
      {
        "latitude": 41.379722,
        "longitude": -73.081111,
        "timestamp": "2024-01-01T11:09:45.484Z"
      },
      {
        "latitude": 41.314722,
        "longitude": -73.086388,
        "timestamp": "2024-01-01T11:15:57.882Z"
      },
      {
        "latitude": 41.261666,
        "longitude": -73.134166,
        "timestamp": "2024-01-01T11:22:04.219Z"
      },
      {
        "latitude": 41.234722,
        "longitude": -73.154722,
        "timestamp": "2024-01-01T11:25:01.849Z"
      },
      {
        "latitude": 41.1775,
        "longitude": -73.195277,
        "timestamp": "2024-01-01T11:31:12.690Z"
      },
      {
        "latitude": 41.148611,
        "longitude": -73.251944,
        "timestamp": "2024-01-01T11:36:07.325Z"
      },
      {
        "latitude": 41.143333,
        "longitude": -73.267777,
        "timestamp": "2024-01-01T11:37:51.714Z"
      },
      {
        "latitude": 41.123055,
        "longitude": -73.316111,
        "timestamp": "2024-01-01T11:41:50.013Z"
      },
      {
        "latitude": 41.122777,
        "longitude": -73.335277,
        "timestamp": "2024-01-01T11:43:45.623Z"
      },
      {
        "latitude": 41.121388,
        "longitude": -73.362777,
        "timestamp": "2024-01-01T11:45:44.355Z"
      },
      {
        "latitude": 41.117777,
        "longitude": -73.3825,
        "timestamp": "2024-01-01T11:47:46.772Z"
      },
      {
        "latitude": 41.108333,
        "longitude": -73.406388,
        "timestamp": "2024-01-01T11:49:43.001Z"
      },
      {
        "latitude": 41.104722,
        "longitude": -73.428333,
        "timestamp": "2024-01-01T11:51:58.503Z"
      },
      {
        "latitude": 41.068055,
        "longitude": -73.494722,
        "timestamp": "2024-01-01T11:57:53.255Z"
      },
      {
        "latitude": 41.050277,
        "longitude": -73.534722,
        "timestamp": "2024-01-01T12:01:13.467Z"
      },
      {
        "latitude": 41.035277,
        "longitude": -73.595277,
        "timestamp": "2024-01-01T12:05:48.370Z"
      },
      {
        "latitude": 41.009722,
        "longitude": -73.644444,
        "timestamp": "2024-01-01T12:10:05.962Z"
      },
      {
        "latitude": 40.997222,
        "longitude": -73.656388,
        "timestamp": "2024-01-01T12:12:09.342Z"
      },
      {
        "latitude": 41.002777,
        "longitude": -73.691944,
        "timestamp": "2024-01-01T12:14:46.050Z"
      },
      {
        "latitude": 41.030277,
        "longitude": -73.744166,
        "timestamp": "2024-01-01T12:19:20.829Z"
      },
      {
        "latitude": 41.059166,
        "longitude": -73.826944,
        "timestamp": "2024-01-01T12:25:54.216Z"
      },
      {
        "latitude": 41.071111,
        "longitude": -73.910555,
        "timestamp": "2024-01-01T12:32:01.128Z"
      },
      {
        "latitude": 41.075277,
        "longitude": -73.919722,
        "timestamp": "2024-01-01T12:33:05.731Z"
      },
      {
        "latitude": 41.090555,
        "longitude": -73.928611,
        "timestamp": "2024-01-01T12:35:19.292Z"
      },
      {
        "latitude": 41.100833,
        "longitude": -73.966111,
        "timestamp": "2024-01-01T12:38:11.258Z"
      },
      {
        "latitude": 41.0975,
        "longitude": -74.040555,
        "timestamp": "2024-01-01T12:43:32.631Z"
      },
      {
        "latitude": 41.119722,
        "longitude": -74.128055,
        "timestamp": "2024-01-01T12:50:10.488Z"
      },
      {
        "latitude": 41.083333,
        "longitude": -74.168888,
        "timestamp": "2024-01-01T12:54:43.003Z"
      },
      {
        "latitude": 41.044444,
        "longitude": -74.191666,
        "timestamp": "2024-01-01T12:58:46.114Z"
      },
      {
        "latitude": 41.023888,
        "longitude": -74.272777,
        "timestamp": "2024-01-01T13:04:55.216Z"
      },
      {
        "latitude": 40.968333,
        "longitude": -74.327222,
        "timestamp": "2024-01-01T13:11:30.377Z"
      },
      {
        "latitude": 40.909722,
        "longitude": -74.388888,
        "timestamp": "2024-01-01T13:18:38.516Z"
      },
      {
        "latitude": 40.848055,
        "longitude": -74.4275,
        "timestamp": "2024-01-01T13:25:08.687Z"
      },
      {
        "latitude": 40.786944,
        "longitude": -74.469444,
        "timestamp": "2024-01-01T13:31:42.489Z"
      },
      {
        "latitude": 40.733888,
        "longitude": -74.537222,
        "timestamp": "2024-01-01T13:38:44.680Z"
      },
      {
        "latitude": 40.676111,
        "longitude": -74.605833,
        "timestamp": "2024-01-01T13:46:09.242Z"
      },
      {
        "latitude": 40.643888,
        "longitude": -74.671111,
        "timestamp": "2024-01-01T13:51:47.097Z"
      },
      {
        "latitude": 40.650833,
        "longitude": -74.749722,
        "timestamp": "2024-01-01T13:57:30.485Z"
      },
      {
        "latitude": 40.647222,
        "longitude": -74.843333,
        "timestamp": "2024-01-01T14:04:17.167Z"
      },
      {
        "latitude": 40.631944,
        "longitude": -74.926388,
        "timestamp": "2024-01-01T14:10:28.013Z"
      },
      {
        "latitude": 40.648611,
        "longitude": -75.011944,
        "timestamp": "2024-01-01T14:16:51.309Z"
      },
      {
        "latitude": 40.668333,
        "longitude": -75.098055,
        "timestamp": "2024-01-01T14:23:21.526Z"
      },
      {
        "latitude": 40.663055,
        "longitude": -75.173333,
        "timestamp": "2024-01-01T14:28:49.451Z"
      },
      {
        "latitude": 40.670277,
        "longitude": -75.215833,
        "timestamp": "2024-01-01T14:31:58.369Z"
      },
      {
        "latitude": 40.658055,
        "longitude": -75.236111,
        "timestamp": "2024-01-01T14:33:50.717Z"
      },
      {
        "latitude": 40.683333,
        "longitude": -75.295833,
        "timestamp": "2024-01-01T14:38:47.358Z"
      },
      {
        "latitude": 40.691111,
        "longitude": -75.335555,
        "timestamp": "2024-01-01T14:41:45.254Z"
      },
      {
        "latitude": 40.689722,
        "longitude": -75.366666,
        "timestamp": "2024-01-01T14:44:00.387Z"
      }
    ]
  },
  {
    "id": 2,
    "name": "Pennsylvania Morning Commute",
    "description": "Early morning route through Pennsylvania countryside",
    "daysAgo": 2,
    "startLocation": "Scranton, PA",
    "endLocation": "Philadelphia, PA",
    "gpsPoints": [
      {
        "latitude": 40.941388,
        "longitude": -76.028333,
        "timestamp": "2024-01-01T05:38:28.000Z"
      },
      {
        "latitude": 40.998333,
        "longitude": -76.01,
        "timestamp": "2024-01-01T05:44:03.128Z"
      },
      {
        "latitude": 41.050277,
        "longitude": -75.986388,
        "timestamp": "2024-01-01T05:49:17.156Z"
      },
      {
        "latitude": 41.059444,
        "longitude": -75.881666,
        "timestamp": "2024-01-01T05:56:51.779Z"
      },
      {
        "latitude": 41.056666,
        "longitude": -75.783611,
        "timestamp": "2024-01-01T06:03:54.897Z"
      },
      {
        "latitude": 41.066666,
        "longitude": -75.701666,
        "timestamp": "2024-01-01T06:09:52.828Z"
      },
      {
        "latitude": 40.980277,
        "longitude": -75.628888,
        "timestamp": "2024-01-01T06:16:42.581Z"
      },
      {
        "latitude": 40.961666,
        "longitude": -75.631388,
        "timestamp": "2024-01-01T06:18:29.555Z"
      },
      {
        "latitude": 40.886111,
        "longitude": -75.651666,
        "timestamp": "2024-01-01T06:25:50.418Z"
      },
      {
        "latitude": 40.811111,
        "longitude": -75.672777,
        "timestamp": "2024-01-01T06:33:08.927Z"
      },
      {
        "latitude": 40.752777,
        "longitude": -75.635277,
        "timestamp": "2024-01-01T06:39:19.937Z"
      },
      {
        "latitude": 40.609444,
        "longitude": -75.576111,
        "timestamp": "2024-01-01T06:49:21.156Z"
      },
      {
        "latitude": 40.572777,
        "longitude": -75.557777,
        "timestamp": "2024-01-01T06:53:05.446Z"
      },
      {
        "latitude": 40.540277,
        "longitude": -75.528611,
        "timestamp": "2024-01-01T06:56:50.390Z"
      },
      {
        "latitude": 40.485,
        "longitude": -75.464166,
        "timestamp": "2024-01-01T07:03:52.795Z"
      },
      {
        "latitude": 40.413611,
        "longitude": -75.414166,
        "timestamp": "2024-01-01T07:11:35.404Z"
      },
      {
        "latitude": 40.3425,
        "longitude": -75.386388,
        "timestamp": "2024-01-01T07:18:39.682Z"
      },
      {
        "latitude": 40.3275,
        "longitude": -75.379722,
        "timestamp": "2024-01-01T07:20:46.475Z"
      },
      {
        "latitude": 40.251944,
        "longitude": -75.3475,
        "timestamp": "2024-01-01T07:28:20.835Z"
      },
      {
        "latitude": 40.178333,
        "longitude": -75.309166,
        "timestamp": "2024-01-01T07:35:53.850Z"
      },
      {
        "latitude": 40.107777,
        "longitude": -75.285555,
        "timestamp": "2024-01-01T07:42:50.324Z"
      },
      {
        "latitude": 40.058333,
        "longitude": -75.328888,
        "timestamp": "2024-01-01T07:48:30.757Z"
      },
      {
        "latitude": 40.007777,
        "longitude": -75.355,
        "timestamp": "2024-01-01T07:53:41.653Z"
      },
      {
        "latitude": 39.963333,
        "longitude": -75.334166,
        "timestamp": "2024-01-01T07:58:11.707Z"
      },
      {
        "latitude": 39.924166,
        "longitude": -75.3625,
        "timestamp": "2024-01-01T08:02:27.829Z"
      },
      {
        "latitude": 39.913888,
        "longitude": -75.344166,
        "timestamp": "2024-01-01T08:04:47.271Z"
      },
      {
        "latitude": 39.908611,
        "longitude": -75.330555,
        "timestamp": "2024-01-01T08:06:20.925Z"
      }
    ]
  },
  {
    "id": 3,
    "name": "Maine to Massachusetts Interstate",
    "description": "Interstate highway route from Portland, ME to Connecticut border",
    "daysAgo": 3,
    "startLocation": "Portland, ME",
    "endLocation": "Hartford, CT",
    "gpsPoints": [
      {
        "latitude": 43.662222,
        "longitude": -70.653888,
        "timestamp": "2024-01-01T14:12:07.000Z"
      },
      {
        "latitude": 43.635,
        "longitude": -70.637222,
        "timestamp": "2024-01-01T14:14:57.262Z"
      },
      {
        "latitude": 43.601944,
        "longitude": -70.586666,
        "timestamp": "2024-01-01T14:19:39.291Z"
      },
      {
        "latitude": 43.598611,
        "longitude": -70.545555,
        "timestamp": "2024-01-01T14:22:30.604Z"
      },
      {
        "latitude": 43.595,
        "longitude": -70.528333,
        "timestamp": "2024-01-01T14:24:14.558Z"
      },
      {
        "latitude": 43.526944,
        "longitude": -70.465555,
        "timestamp": "2024-01-01T14:32:02.683Z"
      },
      {
        "latitude": 43.520277,
        "longitude": -70.448611,
        "timestamp": "2024-01-01T14:33:54.593Z"
      },
      {
        "latitude": 43.469166,
        "longitude": -70.513611,
        "timestamp": "2024-01-01T14:40:32.262Z"
      },
      {
        "latitude": 43.399444,
        "longitude": -70.565555,
        "timestamp": "2024-01-01T14:48:05.582Z"
      },
      {
        "latitude": 43.325555,
        "longitude": -70.606666,
        "timestamp": "2024-01-01T14:55:41.383Z"
      },
      {
        "latitude": 43.248055,
        "longitude": -70.625277,
        "timestamp": "2024-01-01T15:03:11.294Z"
      },
      {
        "latitude": 43.171111,
        "longitude": -70.651944,
        "timestamp": "2024-01-01T15:10:45.126Z"
      },
      {
        "latitude": 43.1175,
        "longitude": -70.730833,
        "timestamp": "2024-01-01T15:18:14.947Z"
      },
      {
        "latitude": 43.085277,
        "longitude": -70.773055,
        "timestamp": "2024-01-01T15:22:29.966Z"
      },
      {
        "latitude": 43.022777,
        "longitude": -70.828888,
        "timestamp": "2024-01-01T15:29:36.785Z"
      },
      {
        "latitude": 42.951944,
        "longitude": -70.858611,
        "timestamp": "2024-01-01T15:36:40.503Z"
      },
      {
        "latitude": 42.88,
        "longitude": -70.884722,
        "timestamp": "2024-01-01T15:43:46.206Z"
      },
      {
        "latitude": 42.834444,
        "longitude": -70.969166,
        "timestamp": "2024-01-01T15:51:05.726Z"
      },
      {
        "latitude": 42.804444,
        "longitude": -71.062222,
        "timestamp": "2024-01-01T15:58:12.095Z"
      },
      {
        "latitude": 42.753611,
        "longitude": -71.128611,
        "timestamp": "2024-01-01T16:04:54.775Z"
      },
      {
        "latitude": 42.683055,
        "longitude": -71.145,
        "timestamp": "2024-01-01T16:11:44.089Z"
      },
      {
        "latitude": 42.6425,
        "longitude": -71.2325,
        "timestamp": "2024-01-01T16:18:59.033Z"
      },
      {
        "latitude": 42.606944,
        "longitude": -71.329166,
        "timestamp": "2024-01-01T16:26:33.771Z"
      },
      {
        "latitude": 42.594444,
        "longitude": -71.372222,
        "timestamp": "2024-01-01T16:29:48.598Z"
      },
      {
        "latitude": 42.559166,
        "longitude": -71.439722,
        "timestamp": "2024-01-01T16:35:37.157Z"
      },
      {
        "latitude": 42.541111,
        "longitude": -71.491944,
        "timestamp": "2024-01-01T16:39:40.181Z"
      },
      {
        "latitude": 42.503333,
        "longitude": -71.529444,
        "timestamp": "2024-01-01T16:44:07.860Z"
      },
      {
        "latitude": 42.448888,
        "longitude": -71.583333,
        "timestamp": "2024-01-01T16:50:33.347Z"
      },
      {
        "latitude": 42.369444,
        "longitude": -71.595833,
        "timestamp": "2024-01-01T16:58:10.710Z"
      },
      {
        "latitude": 42.3325,
        "longitude": -71.670277,
        "timestamp": "2024-01-01T17:04:29.679Z"
      },
      {
        "latitude": 42.294444,
        "longitude": -71.753888,
        "timestamp": "2024-01-01T17:11:24.857Z"
      },
      {
        "latitude": 42.253611,
        "longitude": -71.7975,
        "timestamp": "2024-01-01T17:16:22.481Z"
      },
      {
        "latitude": 42.196944,
        "longitude": -71.844722,
        "timestamp": "2024-01-01T17:22:43.269Z"
      },
      {
        "latitude": 42.188055,
        "longitude": -71.872777,
        "timestamp": "2024-01-01T17:24:52.547Z"
      },
      {
        "latitude": 42.155555,
        "longitude": -71.963611,
        "timestamp": "2024-01-01T17:32:00.039Z"
      },
      {
        "latitude": 42.130833,
        "longitude": -72.060555,
        "timestamp": "2024-01-01T17:39:14.730Z"
      },
      {
        "latitude": 42.063611,
        "longitude": -72.111111,
        "timestamp": "2024-01-01T17:46:34.951Z"
      },
      {
        "latitude": 42.024722,
        "longitude": -72.143333,
        "timestamp": "2024-01-01T17:50:56.069Z"
      },
      {
        "latitude": 41.959444,
        "longitude": -72.195277,
        "timestamp": "2024-01-01T17:58:09.766Z"
      },
      {
        "latitude": 41.9275,
        "longitude": -72.258333,
        "timestamp": "2024-01-01T18:03:34.275Z"
      }
    ]
  },
  {
    "id": 4,
    "name": "Northern Maine Evening Route",
    "description": "Evening delivery route through central and southern Maine",
    "daysAgo": 4,
    "startLocation": "Bangor, ME",
    "endLocation": "Hartford, CT",
    "gpsPoints": [
      {
        "latitude": 44.657222,
        "longitude": -70.153055,
        "timestamp": "2024-01-01T18:32:33.000Z"
      },
      {
        "latitude": 44.596666,
        "longitude": -70.205555,
        "timestamp": "2024-01-01T18:39:19.909Z"
      },
      {
        "latitude": 44.555277,
        "longitude": -70.236111,
        "timestamp": "2024-01-01T18:43:47.328Z"
      },
      {
        "latitude": 44.503055,
        "longitude": -70.214722,
        "timestamp": "2024-01-01T18:48:58.434Z"
      },
      {
        "latitude": 44.472222,
        "longitude": -70.191944,
        "timestamp": "2024-01-01T18:52:17.744Z"
      },
      {
        "latitude": 44.431388,
        "longitude": -70.212222,
        "timestamp": "2024-01-01T18:56:25.495Z"
      },
      {
        "latitude": 44.381944,
        "longitude": -70.249166,
        "timestamp": "2024-01-01T19:01:46.005Z"
      },
      {
        "latitude": 44.3175,
        "longitude": -70.262222,
        "timestamp": "2024-01-01T19:07:58.381Z"
      },
      {
        "latitude": 44.2575,
        "longitude": -70.258888,
        "timestamp": "2024-01-01T19:13:41.768Z"
      },
      {
        "latitude": 44.135555,
        "longitude": -70.225555,
        "timestamp": "2024-01-01T19:21:59.201Z"
      },
      {
        "latitude": 44.104166,
        "longitude": -70.225833,
        "timestamp": "2024-01-01T19:24:58.705Z"
      },
      {
        "latitude": 44.096111,
        "longitude": -70.231388,
        "timestamp": "2024-01-01T19:26:10.668Z"
      },
      {
        "latitude": 44.048888,
        "longitude": -70.255833,
        "timestamp": "2024-01-01T19:30:58.788Z"
      },
      {
        "latitude": 44.007777,
        "longitude": -70.303888,
        "timestamp": "2024-01-01T19:36:05.888Z"
      },
      {
        "latitude": 43.933333,
        "longitude": -70.335277,
        "timestamp": "2024-01-01T19:43:30.772Z"
      },
      {
        "latitude": 43.856666,
        "longitude": -70.323333,
        "timestamp": "2024-01-01T19:50:51.953Z"
      },
      {
        "latitude": 43.775277,
        "longitude": -70.313333,
        "timestamp": "2024-01-01T19:58:39.209Z"
      },
      {
        "latitude": 43.699444,
        "longitude": -70.316111,
        "timestamp": "2024-01-01T20:05:53.019Z"
      },
      {
        "latitude": 43.639166,
        "longitude": -70.336666,
        "timestamp": "2024-01-01T20:11:48.055Z"
      },
      {
        "latitude": 43.575555,
        "longitude": -70.401944,
        "timestamp": "2024-01-01T20:19:21.251Z"
      },
      {
        "latitude": 43.513888,
        "longitude": -70.471111,
        "timestamp": "2024-01-01T20:26:55.737Z"
      },
      {
        "latitude": 43.449166,
        "longitude": -70.533333,
        "timestamp": "2024-01-01T20:34:27.009Z"
      },
      {
        "latitude": 43.376388,
        "longitude": -70.578333,
        "timestamp": "2024-01-01T20:42:03.251Z"
      },
      {
        "latitude": 43.301944,
        "longitude": -70.615555,
        "timestamp": "2024-01-01T20:49:36.241Z"
      },
      {
        "latitude": 43.225555,
        "longitude": -70.636944,
        "timestamp": "2024-01-01T20:57:02.067Z"
      },
      {
        "latitude": 43.153055,
        "longitude": -70.673333,
        "timestamp": "2024-01-01T21:04:23.554Z"
      },
      {
        "latitude": 43.103333,
        "longitude": -70.748888,
        "timestamp": "2024-01-01T21:11:28.154Z"
      },
      {
        "latitude": 43.079166,
        "longitude": -70.775833,
        "timestamp": "2024-01-01T21:14:26.371Z"
      },
      {
        "latitude": 43.016388,
        "longitude": -70.833055,
        "timestamp": "2024-01-01T21:21:37.726Z"
      },
      {
        "latitude": 42.940277,
        "longitude": -70.860833,
        "timestamp": "2024-01-01T21:29:08.222Z"
      },
      {
        "latitude": 42.872777,
        "longitude": -70.887777,
        "timestamp": "2024-01-01T21:35:50.387Z"
      },
      {
        "latitude": 42.834166,
        "longitude": -70.974722,
        "timestamp": "2024-01-01T21:42:56.545Z"
      },
      {
        "latitude": 42.820555,
        "longitude": -71.0175,
        "timestamp": "2024-01-01T21:46:12.114Z"
      },
      {
        "latitude": 42.793055,
        "longitude": -71.106388,
        "timestamp": "2024-01-01T21:52:56.840Z"
      },
      {
        "latitude": 42.721666,
        "longitude": -71.137222,
        "timestamp": "2024-01-01T22:00:05.121Z"
      },
      {
        "latitude": 42.670833,
        "longitude": -71.183888,
        "timestamp": "2024-01-01T22:05:55.793Z"
      },
      {
        "latitude": 42.626111,
        "longitude": -71.275277,
        "timestamp": "2024-01-01T22:13:37.493Z"
      },
      {
        "latitude": 42.602222,
        "longitude": -71.357222,
        "timestamp": "2024-01-01T22:19:48.429Z"
      },
      {
        "latitude": 42.558611,
        "longitude": -71.440833,
        "timestamp": "2024-01-01T22:26:59.877Z"
      },
      {
        "latitude": 42.510277,
        "longitude": -71.520833,
        "timestamp": "2024-01-01T22:34:15.814Z"
      },
      {
        "latitude": 42.446944,
        "longitude": -71.585,
        "timestamp": "2024-01-01T22:41:47.935Z"
      },
      {
        "latitude": 42.371944,
        "longitude": -71.597222,
        "timestamp": "2024-01-01T22:48:59.923Z"
      },
      {
        "latitude": 42.333055,
        "longitude": -71.667777,
        "timestamp": "2024-01-01T22:55:11.897Z"
      },
      {
        "latitude": 42.295555,
        "longitude": -71.749444,
        "timestamp": "2024-01-01T23:01:58.407Z"
      },
      {
        "latitude": 42.256944,
        "longitude": -71.794166,
        "timestamp": "2024-01-01T23:06:49.200Z"
      },
      {
        "latitude": 42.198333,
        "longitude": -71.843888,
        "timestamp": "2024-01-01T23:13:25.017Z"
      },
      {
        "latitude": 42.184444,
        "longitude": -71.884722,
        "timestamp": "2024-01-01T23:16:35.388Z"
      },
      {
        "latitude": 42.175277,
        "longitude": -71.918333,
        "timestamp": "2024-01-01T23:19:07.162Z"
      },
      {
        "latitude": 42.170833,
        "longitude": -71.931111,
        "timestamp": "2024-01-01T23:20:30.912Z"
      },
      {
        "latitude": 42.159722,
        "longitude": -71.954722,
        "timestamp": "2024-01-01T23:22:29.458Z"
      },
      {
        "latitude": 42.142222,
        "longitude": -72.021944,
        "timestamp": "2024-01-01T23:27:31.515Z"
      },
      {
        "latitude": 42.094722,
        "longitude": -72.088055,
        "timestamp": "2024-01-01T23:34:01.933Z"
      },
      {
        "latitude": 42.065,
        "longitude": -72.108333,
        "timestamp": "2024-01-01T23:37:12.450Z"
      }
    ]
  }
];

/**
 * Get all available trips
 * @returns {Array} Array of all trip objects
 */
export function getAllTrips() {
  return TRIPS;
}

/**
 * Get a specific trip by ID
 * @param {number} tripId - The ID of the trip to retrieve
 * @returns {object|null} Trip object or null if not found
 */
export function getTripById(tripId) {
  return TRIPS.find(trip => trip.id === tripId) || null;
}

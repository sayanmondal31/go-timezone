package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call21(lat, lng float64) int {
	if lng < 20.356164 {
		if lng < 12.516067 {
			if lng < 7.718044 {
				if lat < 44.084297 {
					if tzpolygon.Poly[1385].Contains(lat, lng) {
						return 349
					}
					if tzpolygon.Poly[1386].Contains(lat, lng) {
						return 356
					} else {
						return 352
					}
				} else {
					if tzpolygon.Poly[1387].Contains(lat, lng) {
						return 356
					} else {
						return 352
					}
				}
			} else if lat < 38.311983 {
				return 356
			} else if lng < 10.095160 {
				if lat < 41.434667 {
					if tzpolygon.Poly[1388].Contains(lat, lng) {
						return 352
					} else {
						return 356
					}
				} else {
					if tzpolygon.Poly[1389].Contains(lat, lng) {
						return 356
					} else {
						return 352
					}
				}
			} else {
				if tzpolygon.Poly[1390].Contains(lat, lng) {
					return 358
				} else {
					return 356
				}
			}
		} else if lat < 39.997858 {
			if lng < 18.739011 {
				return 356
			} else if lat < 38.441447 {
				return 321
			} else {
				if tzpolygon.Poly[1391].Contains(lat, lng) {
					return 366
				} else {
					return 321
				}
			}
		} else if lng < 16.436115 {
			if lat < 42.709641 {
				if tzpolygon.Poly[1392].Contains(lat, lng) {
					return 375
				} else {
					return 356
				}
			} else if lng < 14.476091 {
				if tzpolygon.Poly[1393].Contains(lat, lng) {
					return 375
				} else {
					return 356
				}
			} else {
				if tzpolygon.Poly[1394].Contains(lat, lng) {
					return 359
				} else {
					return 375
				}
			}
		} else if lat < 42.709641 {
			if lng < 18.396140 {
				if tzpolygon.Poly[1395].Contains(lat, lng) {
					return 356
				}
				if tzpolygon.Poly[1396].Contains(lat, lng) {
					return 359
				} else {
					return 375
				}
			} else if lat < 41.353750 {
				if tzpolygon.Poly[1397].Contains(lat, lng) {
					return 356
				} else {
					return 366
				}
			} else if lng < 19.376152 {
				if tzpolygon.Poly[1398].Contains(lat, lng) {
					return 359
				}
				if tzpolygon.Poly[1399].Contains(lat, lng) {
					return 366
				}
				if tzpolygon.Poly[1400].Contains(lat, lng) {
					return 366
				}
				if tzpolygon.Poly[1401].Contains(lat, lng) {
					return 366
				}
				if tzpolygon.Poly[1402].Contains(lat, lng) {
					return 366
				}
				if tzpolygon.Poly[1403].Contains(lat, lng) {
					return 375
				} else {
					return 353
				}
			} else {
				if tzpolygon.Poly[1404].Contains(lat, lng) {
					return 322
				}
				if tzpolygon.Poly[1405].Contains(lat, lng) {
					return 353
				}
				if tzpolygon.Poly[1406].Contains(lat, lng) {
					return 353
				}
				if tzpolygon.Poly[1407].Contains(lat, lng) {
					return 353
				}
				if tzpolygon.Poly[1408].Contains(lat, lng) {
					return 353
				} else {
					return 366
				}
			}
		} else if lng < 18.396140 {
			if lat < 44.065533 {
				if tzpolygon.Poly[1409].Contains(lat, lng) {
					return 375
				} else {
					return 359
				}
			} else {
				if tzpolygon.Poly[1410].Contains(lat, lng) {
					return 375
				} else {
					return 359
				}
			}
		} else if lat < 44.065533 {
			if lng < 19.376152 {
				if tzpolygon.Poly[1411].Contains(lat, lng) {
					return 322
				}
				if tzpolygon.Poly[1412].Contains(lat, lng) {
					return 322
				}
				if tzpolygon.Poly[1413].Contains(lat, lng) {
					return 353
				} else {
					return 359
				}
			} else {
				if tzpolygon.Poly[1414].Contains(lat, lng) {
					return 353
				}
				if tzpolygon.Poly[1415].Contains(lat, lng) {
					return 359
				}
				if tzpolygon.Poly[1416].Contains(lat, lng) {
					return 359
				}
				if tzpolygon.Poly[1417].Contains(lat, lng) {
					return 359
				} else {
					return 322
				}
			}
		} else if lng < 19.376152 {
			if lat < 44.743478 {
				if tzpolygon.Poly[1418].Contains(lat, lng) {
					return 322
				} else {
					return 359
				}
			} else if lng < 18.886146 {
				if tzpolygon.Poly[1419].Contains(lat, lng) {
					return 375
				} else {
					return 359
				}
			} else {
				if tzpolygon.Poly[1420].Contains(lat, lng) {
					return 359
				}
				if tzpolygon.Poly[1421].Contains(lat, lng) {
					return 375
				} else {
					return 322
				}
			}
		} else {
			if tzpolygon.Poly[1422].Contains(lat, lng) {
				return 359
			}
			if tzpolygon.Poly[1423].Contains(lat, lng) {
				return 359
			}
			if tzpolygon.Poly[1424].Contains(lat, lng) {
				return 375
			} else {
				return 322
			}
		}
	} else if lat < 42.373536 {
		if lng < 23.034051 {
			if lat < 39.914726 {
				if tzpolygon.Poly[1425].Contains(lat, lng) {
					return 366
				} else {
					return 321
				}
			} else if lng < 21.695107 {
				if lat < 41.144131 {
					if lng < 21.025636 {
						if tzpolygon.Poly[1426].Contains(lat, lng) {
							return 321
						}
						if tzpolygon.Poly[1427].Contains(lat, lng) {
							return 321
						}
						if tzpolygon.Poly[1428].Contains(lat, lng) {
							return 362
						} else {
							return 366
						}
					} else {
						if tzpolygon.Poly[1429].Contains(lat, lng) {
							return 362
						}
						if tzpolygon.Poly[1430].Contains(lat, lng) {
							return 366
						} else {
							return 321
						}
					}
				} else if lng < 21.025636 {
					if tzpolygon.Poly[1431].Contains(lat, lng) {
						return 322
					}
					if tzpolygon.Poly[1432].Contains(lat, lng) {
						return 366
					} else {
						return 362
					}
				} else {
					if tzpolygon.Poly[1433].Contains(lat, lng) {
						return 362
					} else {
						return 322
					}
				}
			} else if lat < 41.144131 {
				if tzpolygon.Poly[1434].Contains(lat, lng) {
					return 362
				}
				if tzpolygon.Poly[1435].Contains(lat, lng) {
					return 362
				}
				if tzpolygon.Poly[1436].Contains(lat, lng) {
					return 362
				} else {
					return 321
				}
			} else {
				if tzpolygon.Poly[1437].Contains(lat, lng) {
					return 321
				}
				if tzpolygon.Poly[1438].Contains(lat, lng) {
					return 321
				}
				if tzpolygon.Poly[1439].Contains(lat, lng) {
					return 321
				}
				if tzpolygon.Poly[1440].Contains(lat, lng) {
					return 321
				}
				if tzpolygon.Poly[1441].Contains(lat, lng) {
					return 322
				}
				if tzpolygon.Poly[1442].Contains(lat, lng) {
					return 322
				}
				if tzpolygon.Poly[1443].Contains(lat, lng) {
					return 363
				} else {
					return 362
				}
			}
		} else if lng < 31.630816 {
			if lng < 27.332433 {
				if lat < 40.067370 {
					if tzpolygon.Poly[1444].Contains(lat, lng) {
						return 336
					} else {
						return 321
					}
				} else if lng < 25.183242 {
					if tzpolygon.Poly[1445].Contains(lat, lng) {
						return 363
					} else {
						return 321
					}
				} else if lat < 41.220453 {
					if tzpolygon.Poly[1446].Contains(lat, lng) {
						return 336
					} else {
						return 321
					}
				} else if lng < 26.257838 {
					if tzpolygon.Poly[1447].Contains(lat, lng) {
						return 321
					} else {
						return 363
					}
				} else {
					if tzpolygon.Poly[1448].Contains(lat, lng) {
						return 321
					}
					if tzpolygon.Poly[1449].Contains(lat, lng) {
						return 363
					} else {
						return 336
					}
				}
			} else {
				if tzpolygon.Poly[1450].Contains(lat, lng) {
					return 363
				} else {
					return 336
				}
			}
		} else {
			return 336
		}
	} else if lng < 30.480486 {
		if lng < 29.207957 {
			if lng < 24.782060 {
				if lng < 22.569112 {
					if lat < 43.897480 {
						if tzpolygon.Poly[1451].Contains(lat, lng) {
							return 363
						}
						if tzpolygon.Poly[1452].Contains(lat, lng) {
							return 363
						} else {
							return 322
						}
					} else {
						if tzpolygon.Poly[1453].Contains(lat, lng) {
							return 326
						}
						if tzpolygon.Poly[1454].Contains(lat, lng) {
							return 326
						}
						if tzpolygon.Poly[1455].Contains(lat, lng) {
							return 363
						} else {
							return 322
						}
					}
				} else if lat < 43.897480 {
					if tzpolygon.Poly[1456].Contains(lat, lng) {
						return 322
					}
					if tzpolygon.Poly[1457].Contains(lat, lng) {
						return 326
					} else {
						return 363
					}
				} else {
					if tzpolygon.Poly[1458].Contains(lat, lng) {
						return 322
					}
					if tzpolygon.Poly[1459].Contains(lat, lng) {
						return 322
					}
					if tzpolygon.Poly[1460].Contains(lat, lng) {
						return 363
					} else {
						return 326
					}
				}
			} else {
				if tzpolygon.Poly[1461].Contains(lat, lng) {
					return 339
				}
				if tzpolygon.Poly[1462].Contains(lat, lng) {
					return 363
				} else {
					return 326
				}
			}
		} else {
			if tzpolygon.Poly[1463].Contains(lat, lng) {
				return 326
			} else {
				return 339
			}
		}
	} else if lng < 36.674992 {
		if tzpolygon.Poly[1464].Contains(lat, lng) {
			return 350
		} else {
			return 361
		}
	} else {
		if tzpolygon.Poly[1465].Contains(lat, lng) {
			return 281
		} else {
			return 350
		}
	}
}

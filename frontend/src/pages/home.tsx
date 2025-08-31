import { useEffect, useState } from "react";
import { v4 as uuidv4 } from "uuid";
import axios from "axios";
import useWebSocket, { ReadyState } from "react-use-websocket";
import { Header } from "@/components/layout/header";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { EXCHANGE } from "@/constants/web3";
import { safeJsonParse } from "@/utils";

interface IListingData {
  title: string;
  description: string;
  url: string;
}

type ExchangeType = "binance" | "bybit" | "okx" | string;

export const HomePage = () => {
  const [data, setData] = useState<Record<string, IListingData>>({});
  const [dataKey, setDataKey] = useState<"listing" | string>("listing");
  const [exchange, setExchange] = useState<ExchangeType>("binance");

  const [messageHistory, setMessageHistory] = useState<
    Array<MessageEvent<any> | string>
  >([]);
  const [message, setMessage] = useState<string>("");

  const { sendMessage, lastMessage, readyState } = useWebSocket(
    `ws://localhost:8080/ws?dataKey=${dataKey}&exchange=${exchange}&interval=1s`,
    {
      onOpen: () => console.log("WebSocket connection open"),
      onClose: () => console.log("WebSocket connection closed"),
      // onMessage: (event) => console.log("Received message:", event.data),
      onError: (event) => console.error("WebSocket error:", event),
      shouldReconnect: () => true,
      reconnectInterval: 3000,
      reconnectAttempts: 5,
    }
  );

  // useEffect(() => {
  //   axios.post("https://announcements.bybit.com/x-api/announcements/api/search/v1/index/announcement-posts_en", {
  //     query: "",
  //     page: 1,
  //     hitsPerPage: 50,
  //     filters: "category.key: 'new_crypto'"
  //   })
  //     .then((res) => console.log(res.data))
  //     .catch((err) => console.log(err))
  // }, [])

  useEffect(() => {
    if (lastMessage !== null) {
      setMessageHistory((prev) => [...prev, lastMessage]);
      
      const parsedData = JSON.parse(lastMessage.data);
      setData(Object.fromEntries(Object.entries(parsedData).map(([k, v]) => [k, safeJsonParse(v as string)])));
    }
  }, [lastMessage])

  return (
    <div className="w-full px-10 py-5">
      <Header />
      <main className="w-full flex flex-col justify-center items center">
        <Tabs
          className="mx-auto mt-10"
          defaultValue={EXCHANGE.centralized[0]}
          onValueChange={(value) => setExchange(value.toLowerCase())}
        >
          <TabsList>
            {EXCHANGE.centralized.map((name) => (
              <TabsTrigger key={uuidv4()} value={name}>
                {name}
              </TabsTrigger>
            ))}
          </TabsList>
          {EXCHANGE.centralized.map((name) => (
            <TabsContent key={uuidv4()} value={name}>
              <Table>
                <TableCaption>New Listings</TableCaption>
                <TableHeader>
                  <TableRow>
                    <TableHead>Title</TableHead>
                    <TableHead>Description</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {Object.entries(data).map(([key, listing]) => {
                    console.log(listing?.title && listing)
                    if (listing?.title && listing?.description) {
                      return (
                        <TableRow key={key}>
                          <TableCell>{listing.title}</TableCell>
                          <TableCell>{listing.url}</TableCell>
                        </TableRow>
                      );
                    }

                    return null;
                  })}
                </TableBody>
              </Table>
            </TabsContent>
          ))}
        </Tabs>
      </main>
    </div>
  );
};

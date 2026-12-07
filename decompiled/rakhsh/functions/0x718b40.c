// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Config.OpenCarrier
// address: 0x718b40
// body: available
// range: 0x718b40-0x718e95 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00718e18) */
/* Golang function info: {@address 00a64058 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:97
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Config.OpenCarrier() ???
   Golang signature [params_missing, return_info_missing]: func (Config) OpenCarrier(???) ???
   Golang method in type {@address 00812660 tunnel.Config} */

internal_abi_ITab *
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Config_OpenCarrier
          (pxcloud_next_internal_tunnel_Config self)

{
  net_UDPAddr *laddr;
  net_UDPAddr *pnVar1;
  internal_abi_ITab *piVar2;
  net_UDPConn *self_00;
  uint64 val;
  pxcloud_next_internal_tunnel_pinnedPacketConn *ppVar3;
  undefined8 extraout_RCX;
  int extraout_RBX;
  internal_abi_Type *piVar4;
  undefined8 uVar5;
  undefined1 auVar6 [16];
  string sVar7;
  error eVar8;
  net_PacketConn nVar9;
  multireturn_net_UDPConn___error_ mVar10;
  internal_abi_Type *local_98;
  undefined *puStack_90;
  internal_abi_Type *local_88;
  unsafe_Pointer pvStack_80;
  internal_abi_Type *local_78;
  undefined8 uStack_70;
  string local_68;
  string local_58;
  int local_48;
  int iStack_40;
  code *local_38;
  undefined *local_30;
  undefined8 local_28;
  internal_abi_Type **local_20;
  undefined8 local_18;
  undefined8 local_10;
  
  piVar4 = (internal_abi_Type *)0x0;
  uVar5 = 0;
  while (&local_88 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  auVar6 = pxcloud_next_internal_tunnel_Endpoint(self.Listen.str,self.Listen.len);
  laddr = auVar6._0_8_;
  if (auVar6._8_8_ != 0) {
    return (internal_abi_ITab *)0x0;
  }
  auVar6 = pxcloud_next_internal_tunnel_Endpoint(self.Peer.str,self.Peer.len);
  pnVar1 = auVar6._0_8_;
  if (auVar6._8_8_ != 0) {
    return (internal_abi_ITab *)0x0;
  }
  if (((self.Carrier.len == 6) && (*(sdword *)self.Carrier.str == 0x74776172)) &&
     (*(short *)(self.Carrier.str + 4) == 0x7063)) {
    sVar7 = net::net_IP_String(laddr->IP);
    local_58 = net::net_IP_String(pnVar1->IP);
    local_48 = laddr->Port;
    iStack_40 = pnVar1->Port;
    local_68 = sVar7;
    piVar2 = (internal_abi_ITab *)
             pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_Open
                       (sVar7.str,sVar7.len,local_58.str,local_58.len);
    return piVar2;
  }
  sVar7.len = 4;
  sVar7.str = "udp4";
  mVar10 = net::net_ListenUDP(sVar7,laddr);
  self_00 = mVar10.~r0;
  if (mVar10.~r1.tab != (error_itab *)0x0) {
    return (internal_abi_ITab *)0x0;
  }
  pxcloud-next/internal/socketbuffer::pxcloud_next_internal_socketbuffer_ConfigureReceive
            (&net::_net_UDPConn__implements__syscall_Conn__itab,self_00);
  local_98 = &int___Int_type;
  puStack_90 = &DAT_0083a9b8;
  local_88 = piVar4;
  pvStack_80 = (unsafe_Pointer)uVar5;
  local_78 = piVar4;
  uStack_70 = uVar5;
  pvStack_80 = runtime::runtime_convT64(val);
  local_88 = &int___Int_type;
  if (extraout_RBX == 0) {
    local_78 = (internal_abi_Type *)0x0;
  }
  else {
    local_78 = *(internal_abi_Type **)(extraout_RBX + 8);
  }
  local_38 = pxcloud_next_internal_tunnel_Config_OpenCarrier_Printf_func1;
  local_28 = 0x44;
  local_30 = &DAT_00835270;
  local_18 = 3;
  local_10 = 3;
  local_20 = &local_98;
  uStack_70 = extraout_RCX;
  log::log___Logger__output(DAT_00b33da0);
  eVar8 = net::net___conn__SetWriteBuffer(&self_00->conn,0x200000);
  nVar9 = (net_PacketConn)
          pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_BatchUDP(self_00,eVar8.data);
  ppVar3 = runtime::runtime_newobject
                     (&pxcloud_next_internal_tunnel_pinnedPacketConn___Struct_type.Type);
  ppVar3->PacketConn = nVar9;
  ppVar3->peer = pnVar1;
  return &_pxcloud_next_internal_tunnel_pinnedPacketConn__implements__net_PacketConn__itab;
}


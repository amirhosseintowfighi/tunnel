// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*pinnedPacketConn).ReadFrom
// address: 0x718a20
// body: available
// range: 0x718a20-0x718b35 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64000 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:85
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*pinnedPacketConn).ReadFrom(8,
   struct? {8, 8, 8}) ???
   Golang signature [from_rtti_method]: func (*pinnedPacketConn) ReadFrom([]uint8) (int, net.Addr,
   error)
   Golang method in type {@address 007f2700 *tunnel.pinnedPacketConn} */

multireturn_int_net_Addr_error_
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___pinnedPacketConn__ReadFrom
          (pxcloud_next_internal_tunnel_pinnedPacketConn *self,__uint8 param_2)

{
  char cVar1;
  multireturn_int_net_Addr_error_ mVar2;
  multireturn_int_net_Addr_error_ mVar3;
  undefined1 uStack0000000000000000;
  pxcloud_next_internal_tunnel_pinnedPacketConn *self_spill;
  __uint8 param_2_spill;
  __uint8 in_stack_ffffffffffffffb0;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  do {
    mVar2 = (*((self->PacketConn).tab)->ReadFrom)((self->PacketConn).data,in_stack_ffffffffffffffb0)
    ;
    if (mVar2.~r2.tab != (error_itab *)0x0) {
      return mVar2;
    }
  } while (((mVar2.~r1.tab != (net_Addr_itab *)&net::_net_UDPAddr__implements__net_Addr__itab) ||
           ((uint8 *)self->peer->Port != mVar2.~r1.data[1].array)) ||
          (cVar1 = net::net_IP_Equal(*mVar2.~r1.data), cVar1 == '\0'));
  mVar3.~r2 = (error)ZEXT816(0);
  mVar3.~r0 = mVar2.~r0;
  mVar3.~r1.tab = (net_Addr_itab *)mVar2.~r1.tab;
  mVar3.~r1.data = (unsafe_Pointer)mVar2.~r1.data;
  return mVar3;
}


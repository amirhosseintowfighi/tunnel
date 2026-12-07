// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*inputQueue).put
// address: 0x7157a0
// body: available
// range: 0x7157a0-0x715ac4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63b90 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/input.go:26
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*inputQueue).put(8) ???
   Golang signature [params_missing, return_info_missing]: func (*inputQueue) put(???) ???
   Golang method in type {@address 007bd2a0 *tunnel.inputQueue} */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___inputQueue__put
               (pxcloud_next_internal_tunnel_inputQueue *self)

{
  char cVar1;
  uint8 (*oldPtr) [1];
  int in_RCX;
  char extraout_BL;
  undefined8 in_RBX;
  undefined8 in_RSI;
  int iVar2;
  undefined8 in_RDI;
  undefined8 in_R8;
  undefined8 in_R9;
  undefined8 in_R10;
  undefined1 in_R11B;
  __uint8 _Var3;
  undefined1 uStack0000000000000000;
  pxcloud_next_internal_tunnel_inputQueue *self_spill;
  uint8 (*pauStack0000000000000010) [1];
  int iStack0000000000000018;
  int iStack0000000000000020;
  undefined8 uStack0000000000000028;
  undefined8 uStack0000000000000030;
  undefined8 uStack0000000000000038;
  undefined8 uStack0000000000000040;
  undefined1 uStack0000000000000048;
  
  iStack0000000000000018 = in_RCX;
  pauStack0000000000000010 = (uint8 (*) [1])in_RBX;
  uStack0000000000000028 = in_RSI;
  iStack0000000000000020 = in_RDI;
  uStack0000000000000030 = in_R8;
  uStack0000000000000038 = in_R9;
  uStack0000000000000040 = in_R10;
  uStack0000000000000048 = in_R11B;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  if ((self->direct != (chan_tunnel_packet)0x0) &&
     (cVar1 = pxcloud_next_internal_tunnel_classifyLane
                        (pauStack0000000000000010,iStack0000000000000018,iStack0000000000000020,
                         (self->config).Profile.str,(self->config).Profile.len,
                         (self->config).TCPDatagrams), extraout_BL != '\0')) {
    if ((cVar1 == '\x02') && (iStack0000000000000018 <= (self->config).MTU)) {
      uStack0000000000000048 = 2;
      oldPtr = runtime::runtime_newobject(&_1_uint8___Array_type.Type);
      (*oldPtr)[0] = 2;
      if (iStack0000000000000018 + 1U < 2) {
        iStack0000000000000020 = 1;
        iVar2 = 1;
      }
      else {
        _Var3 = runtime::runtime_growslice
                          (oldPtr,iStack0000000000000018 + 1U,1,iStack0000000000000018,
                           &uint8___Uint8_type);
        iStack0000000000000020 = _Var3.cap;
        iVar2 = _Var3.len;
        oldPtr = (uint8 (*) [1])_Var3.array;
      }
      runtime::runtime_memmove(oldPtr + 1,pauStack0000000000000010,iStack0000000000000018);
      pauStack0000000000000010 = oldPtr;
      iStack0000000000000018 = iVar2;
      pxcloud_next_internal_tunnel_enqueue(self->bulk);
      return;
    }
    if ((extraout_BL != '\0') && (cVar1 == '\x01')) {
      pxcloud_next_internal_tunnel_enqueue
                (self->direct,pauStack0000000000000010,iStack0000000000000018,iStack0000000000000020
                 ,uStack0000000000000028,uStack0000000000000030,uStack0000000000000038,
                 uStack0000000000000040,uStack0000000000000048,self->stats,10);
      return;
    }
  }
  pxcloud_next_internal_tunnel_enqueue
            (self->regular,pauStack0000000000000010,iStack0000000000000018,iStack0000000000000020,
             uStack0000000000000028,uStack0000000000000030,uStack0000000000000038,
             uStack0000000000000040,uStack0000000000000048,self->stats,0);
  return;
}

